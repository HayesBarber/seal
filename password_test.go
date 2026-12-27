package main

import (
	"github.com/creack/pty"
	"golang.org/x/term"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

func TestPassword(t *testing.T) {
	f, e := os.Open(os.DevNull)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if _, e = terminalPrompt(f, io.Discard)(false); e == nil {
		t.Fatal("accepted redirected input")
	}
	for _, entries := range [][]string{{"pw", "pw"}, {"pw", "bad"}, {""}, {"pw", ""}, {"pw"}} {
		master, slave, e := pty.Open()
		if e != nil {
			t.Fatal(e)
		}
		defer master.Close()
		defer slave.Close()
		fd := int(slave.Fd())
		before, _ := term.GetState(fd)
		reader, writer := io.Pipe()
		done := make(chan bool, 1)
		go func() {
			p, e := terminalPrompt(slave, writer)(len(entries) != 1 || entries[0] == "")
			writer.Close()
			done <- e == nil && string(p) == "pw"
		}()
		for _, entry := range entries {
			buf := make([]byte, 128)
			if _, e = reader.Read(buf); e != nil {
				t.Fatal(e)
			}
			deadline := time.Now().Add(time.Second)
			for {
				state, err := term.GetState(fd)
				if err != nil || time.Now().After(deadline) {
					t.Fatal("echo stayed on")
				}
				if !reflect.DeepEqual(before, state) {
					break
				}
				time.Sleep(time.Millisecond)
			}
			master.WriteString(entry + "\n")
			reader.Read(buf)
		}
		ok := <-done
		after, _ := term.GetState(fd)
		if ok != (entries[len(entries)-1] == "pw") || !reflect.DeepEqual(before, after) {
			t.Fatal(entries, ok)
		}
	}
}
