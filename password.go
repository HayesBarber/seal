package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
	"io"
	"os"
)

func terminalPrompt(in *os.File, out io.Writer) promptFunc {
	return passwordPrompt(context.Background(), in, out)
}
func passwordPrompt(ctx context.Context, in *os.File, out io.Writer) promptFunc {
	return func(encrypt bool) ([]byte, error) {
		fd := int(in.Fd())
		if !term.IsTerminal(fd) {
			return nil, errors.New("password input requires a terminal")
		}
		read := func(label string) ([]byte, error) {
			fmt.Fprint(out, label)
			p, e := readSecret(ctx, fd)
			fmt.Fprintln(out)
			if e == nil && len(p) == 0 {
				e = errors.New("password is empty")
			}
			return p, e
		}
		p, e := read("Password: ")
		if e == nil && encrypt {
			confirm, err := read("Confirm password: ")
			defer clear(confirm)
			e = err
			if e == nil && !bytes.Equal(p, confirm) {
				e = errors.New("passwords differ")
			}
		}
		if e != nil {
			clear(p)
			return nil, e
		}
		return p, nil
	}
}

func readSecret(ctx context.Context, fd int) (password []byte, err error) {
	state, err := unix.IoctlGetTermios(fd, unix.TIOCGETA)
	if err != nil {
		return nil, err
	}
	hidden := *state
	hidden.Lflag &^= unix.ECHO
	if err = unix.IoctlSetTermios(fd, unix.TIOCSETA, &hidden); err != nil {
		return nil, err
	}
	defer func() {
		if restore := unix.IoctlSetTermios(fd, unix.TIOCSETA, state); restore != nil {
			clear(password)
			password = nil
			err = restore
		}
	}()
	poll := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	var buf [256]byte
	defer clear(buf[:])
	for {
		if ctx.Err() != nil {
			clear(password)
			return nil, ctx.Err()
		}
		ready, e := unix.Poll(poll, 50)
		if e == unix.EINTR || ready == 0 && e == nil {
			continue
		}
		if e != nil {
			clear(password)
			return nil, e
		}
		n, e := unix.Read(fd, buf[:])
		if e != nil || n == 0 {
			clear(password)
			if e == nil {
				e = io.EOF
			}
			return nil, e
		}
		password = append(password, buf[:n]...)
		if password[len(password)-1] == '\n' {
			return password[:len(password)-1], nil
		}
	}
}
