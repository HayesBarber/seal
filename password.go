package main

import (
	"bytes"
	"errors"
	"fmt"
	"golang.org/x/term"
	"io"
	"os"
)

func terminalPrompt(in *os.File, out io.Writer) promptFunc {
	return func(encrypt bool) ([]byte, error) {
		fd := int(in.Fd())
		if !term.IsTerminal(fd) {
			return nil, errors.New("password input requires a terminal")
		}
		read := func(label string) ([]byte, error) {
			fmt.Fprint(out, label)
			p, e := term.ReadPassword(fd)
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
