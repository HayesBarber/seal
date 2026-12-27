package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
)

type promptFunc func(bool) ([]byte, error)

func process(r request, prompt promptFunc) (string, error) {
	if r.obfuscate {
		return "", errors.New("filename obfuscation is unavailable")
	}
	f, err := os.OpenFile(r.path, os.O_RDWR|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, syscall.ELOOP) {
		return "symbolic link", nil
	}
	if errors.Is(err, syscall.EISDIR) && r.recursive {
		return "", errors.New("recursive processing is unavailable")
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
	const maxEnvelope = limit + limit/4096 + 512
	if info.Size() > maxEnvelope || (!sealed && info.Size() > limit) {
		return "", fmt.Errorf("size %d exceeds the limit", info.Size())
	}
	data := make([]byte, int(info.Size()))
	defer clear(data)
	if _, err = io.ReadFull(f, data); err != nil {
		return "", err
	}
	size, err := originalSize(data)
	if err != nil {
		return "", err
	}
	if size > limit {
		return "", fmt.Errorf("size %d exceeds 256 MiB", size)
	}
	if sealed && encrypt {
		return "already encrypted", nil
	}
	password, err := prompt(encrypt)
	defer clear(password)
	if err != nil {
		return "", err
	}
	transform := decode
	if encrypt {
		transform = encode
	}
	result, err := transform(data, password)
	if err != nil {
		return "", err
	}
	defer clear(result)
	current, err := f.Stat()
	if err != nil {
		return "", err
	}
	if current.Size() != info.Size() || current.Sys().(*syscall.Stat_t).Nlink != 1 || !current.ModTime().Equal(info.ModTime()) {
		return "", errors.New("file changed during processing")
	}
	if _, err = f.WriteAt(result, 0); err != nil {
		return "", err
	}
	if err = f.Truncate(int64(len(result))); err != nil {
		return "", err
	}
	return "", f.Sync()
}
