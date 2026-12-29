package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

type promptFunc func(bool) ([]byte, error)

type operations struct {
	input  io.Reader
	remove func(string) error
	write  func(*os.File, []byte, int64) (int, error)
	rename func(string, string, uint32) error
}

type snapshot struct {
	path string
	info os.FileInfo
}

func (s snapshot) check() error {
	current, err := os.Lstat(s.path)
	if err != nil {
		return err
	}
	if !os.SameFile(current, s.info) || current.Size() != s.info.Size() || !current.ModTime().Equal(s.info.ModTime()) || current.Sys().(*syscall.Stat_t).Nlink != 1 {
		return fmt.Errorf("%s changed during processing", s.path)
	}
	return nil
}

type result struct{ source, output snapshot }

func (r request) renameFunc() func(string, string, uint32) error {
	rename := unix.RenamexNp
	if r.ops != nil && r.ops.rename != nil {
		rename = r.ops.rename
	}
	return rename
}

func process(r request, prompt promptFunc) (string, error) {
	return processFile(r, prompt, r.renameFunc())
}

func processFile(r request, prompt promptFunc, rename func(string, string, uint32) error) (skip string, err error) {
	input, skip, err := prepare(r)
	if input == nil {
		return skip, err
	}
	defer input.file.Close()
	password, err := prompt(r.operation == "encrypt")
	if err != nil {
		return "", err
	}
	return "", input.transfer(newCommandKeys(password), rename)
}

type preparedInput struct {
	request
	file *os.File
	info os.FileInfo
}

func prepare(r request) (*preparedInput, string, error) {
	f, err := os.OpenFile(r.path, syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, syscall.ELOOP) {
		return nil, "symbolic link", nil
	}
	if err != nil {
		return nil, "", err
	}
	info, skip, err := selectInput(r, f)
	if err != nil || skip != "" {
		f.Close()
		return nil, skip, err
	}
	return &preparedInput{r, f, info}, "", nil
}

func selectInput(r request, f *os.File) (os.FileInfo, string, error) {
	info, err := f.Stat()
	if err != nil {
		return nil, "", err
	}
	if !info.Mode().IsRegular() {
		return nil, "", errors.New("expected a regular file")
	}
	if info.Sys().(*syscall.Stat_t).Nlink > 1 {
		return nil, "multiple hard links", nil
	}
	var prefix [4]byte
	_, err = f.ReadAt(prefix[:], 0)
	if err != nil && err != io.EOF {
		return nil, "", err
	}
	sealed := string(prefix[:]) == "SEAL"
	encrypt := r.operation == "encrypt"
	if !sealed && !encrypt {
		return nil, "ordinary plaintext", nil
	}
	if sealed {
		var header [prefixSize + maxEnvelope + 512]byte
		n, e := f.ReadAt(header[:], 0)
		if e != nil && e != io.EOF {
			return nil, "", e
		}
		if _, e = inspect(header[:n], info.Size()); e != nil {
			return nil, "", e
		}
		if encrypt {
			return nil, "already encrypted", nil
		}
	}
	if err = r.interruption(); err != nil {
		return nil, "", err
	}
	return info, "", nil
}

func (input *preparedInput) transfer(keys *commandKeys, rename func(string, string, uint32) error) (err error) {
	r, f, info := input.request, input.file, input.info
	encrypt := r.operation == "encrypt"
	if err = r.interruption(); err != nil {
		return err
	}
	dir := filepath.Dir(r.path)
	var raw [16]byte
	rand.Read(raw[:])
	tmp := filepath.Join(dir, ".seal-tmp-"+hex.EncodeToString(raw[:]))
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	closed, published := false, false
	defer func() {
		if !closed {
			err = errors.Join(err, out.Close())
		}
		if !published {
			err = errors.Join(err, os.Remove(tmp))
		}
	}()
	writer := &transferWriter{file: out, request: r}
	var name string
	if encrypt {
		if r.obfuscate {
			name = filepath.Base(r.path)
		}
		err = keys.encryptStream(writer, io.LimitReader(f, info.Size()), name)
	} else {
		name, err = keys.decryptStream(writer, f)
	}
	if err != nil {
		return err
	}
	source := snapshot{r.path, info}
	if err = source.check(); err != nil {
		return err
	}
	if err = out.Sync(); err != nil {
		return err
	}
	output, err := out.Stat()
	if err != nil {
		return err
	}
	closed = true
	if err = out.Close(); err != nil {
		return err
	}
	target, err := destination(r.path, r.operation, name)
	if err != nil {
		return err
	}
	for {
		if r.obfuscate {
			target, err = randomTarget(dir, rand.Reader)
			if err != nil {
				return err
			}
		}
		if err = r.interruption(); err != nil {
			return err
		}
		err = rename(tmp, target, unix.RENAME_EXCL)
		if !errors.Is(err, os.ErrExist) {
			break
		}
		if !r.obfuscate {
			return fmt.Errorf("%s already exists", target)
		}
	}
	if err != nil {
		return fmt.Errorf("publish %s: %w", target, err)
	}
	published = true
	parent, err := os.Open(dir)
	if err != nil {
		return err
	}
	if err = errors.Join(parent.Sync(), parent.Close()); err != nil {
		return err
	}
	if r.record != nil {
		*r.record = append(*r.record, result{source, snapshot{target, output}})
	}
	if r.out != nil {
		_, err = fmt.Fprintln(r.out, filepath.Base(target))
	}
	return err
}

type transferWriter struct {
	file    *os.File
	request request
	offset  int64
}

func (w *transferWriter) Write(b []byte) (int, error) {
	if err := w.request.interruption(); err != nil {
		return 0, err
	}
	write := (*os.File).WriteAt
	if ops := w.request.ops; ops != nil && ops.write != nil {
		write = ops.write
	}
	n, err := write(w.file, b, w.offset)
	w.offset += int64(n)
	return n, err
}

func randomTarget(dir string, random io.Reader) (string, error) {
	var raw [16]byte
	for {
		if _, err := io.ReadFull(random, raw[:]); err != nil {
			return "", err
		}
		target := filepath.Join(dir, hex.EncodeToString(raw[:]))
		_, err := os.Lstat(target)
		if errors.Is(err, os.ErrNotExist) {
			return target, nil
		}
		if err != nil {
			return "", err
		}
	}
}

func (r request) interruption() error {
	if r.interrupt == nil {
		return nil
	}
	return (*r.interrupt).Err()
}

func destination(path, operation, name string) (string, error) {
	if operation == "encrypt" {
		return path + ".seal", nil
	}
	if name != "" {
		if name == "." || name == ".." || strings.ContainsAny(name, "/\x00") {
			return "", damaged
		}
		return filepath.Join(filepath.Dir(path), name), nil
	}
	if strings.HasSuffix(path, ".seal") {
		return strings.TrimSuffix(path, ".seal"), nil
	}
	return path + ".decrypted", nil
}
