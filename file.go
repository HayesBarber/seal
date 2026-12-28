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
	write  func(*os.File, []byte, int64) (int, error)
	rename func(string, string, uint32) error
}

func process(r request, prompt promptFunc) (string, error) {

	rename := unix.RenamexNp
	if r.ops != nil && r.ops.rename != nil {
		rename = r.ops.rename
	}
	return processFile(r, prompt, rename)
}
func processFile(r request, prompt promptFunc, rename func(string, string, uint32) error) (string, error) {
	f, err := os.OpenFile(r.path, os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, syscall.ELOOP) {
		return "symbolic link", nil
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("expected a regular file")
	}
	if info.Sys().(*syscall.Stat_t).Nlink > 1 {
		return "multiple hard links", nil
	}
	var prefix [4]byte
	_, err = f.ReadAt(prefix[:], 0)
	if err != nil && err != io.EOF {
		return "", err
	}
	sealed := string(prefix[:]) == "SEAL"
	encrypt := r.operation == "encrypt"
	if !sealed && !encrypt {
		return "ordinary plaintext", nil
	}
	const maxEnvelope = limit + limit/4096 + 768
	if info.Size() > maxEnvelope || (!sealed && info.Size() > limit) {
		return "", fmt.Errorf("size %d exceeds the limit", info.Size())
	}
	var data []byte
	if r.input != nil {
		data = *r.input
	}
	if cap(data) < int(info.Size()) {
		data = make([]byte, int(info.Size()))
		if r.input != nil {
			*r.input = data
		}
	}
	data = data[:info.Size()]
	defer clear(data)
	if _, err = io.ReadFull(f, data); err != nil {
		return "", err
	}
	size, err := originalSize(data)
	if err != nil {
		return "", err
	}
	if size > limit+255 {
		return "", fmt.Errorf("size %d exceeds 256 MiB", size)
	}
	if sealed && encrypt {
		return "already encrypted", nil
	}
	if ctxErr := r.interruption(); ctxErr != nil {
		return "", ctxErr
	}
	password, err := prompt(encrypt)
	if err != nil {
		return "", err
	}
	if ctxErr := r.interruption(); ctxErr != nil {
		return "", ctxErr
	}
	var result []byte
	var name string
	if encrypt {
		if r.obfuscate {
			name = filepath.Base(r.path)
			r.target, err = randomTarget(filepath.Dir(r.path), rand.Reader)
			if err != nil {
				return "", err
			}
		}
		result, err = encodeNamed(data, password, name)
	} else {
		result, name, err = decodeNamed(data, password)
		if err == nil && name != "" && name != filepath.Base(r.path) {
			r.target = filepath.Join(filepath.Dir(r.path), name)
		}
	}
	if err != nil {
		return "", err
	}
	if r.target != "" {
		if _, err = os.Lstat(r.target); err == nil {
			clear(result)
			return "", fmt.Errorf("%s already exists", r.target)
		} else if !errors.Is(err, os.ErrNotExist) {
			clear(result)
			return "", err
		}
	}
	defer clear(result)
	current, err := f.Stat()
	if err != nil {
		return "", err
	}
	if current.Size() != info.Size() || current.Sys().(*syscall.Stat_t).Nlink != 1 || !current.ModTime().Equal(info.ModTime()) {
		return "", errors.New("file changed during processing")
	}
	if ctxErr := r.interruption(); ctxErr != nil {
		return "", ctxErr
	}
	write := (*os.File).WriteAt
	if r.ops != nil && r.ops.write != nil {
		write = r.ops.write
	}
	// Finish the overwrite and rename before checking cancellation again.
	if _, err = write(f, result, 0); err != nil {
		return "", err
	}
	if err = f.Truncate(int64(len(result))); err != nil {
		return "", err
	}
	if err = f.Sync(); err != nil {
		return "", err
	}
	if r.target != "" {
		if err = rename(r.path, r.target, unix.RENAME_EXCL); err != nil {
			return "", fmt.Errorf("contents %sed, rename to %s failed: %w", r.operation, r.target, err)
		}
		if r.out != nil {
			_, err = fmt.Fprintln(r.out, filepath.Base(r.target))
		}
	}
	return "", err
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
