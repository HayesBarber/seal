package main

import (
	"context"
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

func TestInterruptPrompt(t *testing.T) {
	master, slave, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer master.Close()
	defer slave.Close()
	fd := int(slave.Fd())
	before, err := term.GetState(fd)
	if err != nil {
		t.Fatal(err)
	}
	path := t.TempDir() + "/plain"
	if err := os.WriteFile(path, []byte("plain"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan int, 1)
	go func() {
		done <- run(ctx, []string{"encrypt", path}, passwordPrompt(ctx, slave, io.Discard), io.Discard, io.Discard)
	}()
	deadline := time.Now().Add(time.Second)
	for {
		state, err := term.GetState(fd)
		if err != nil || time.Now().After(deadline) {
			t.Fatal("prompt timeout")
		}
		if !reflect.DeepEqual(before, state) {
			break
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case code := <-done:
		after, _ := term.GetState(fd)
		data, err := os.ReadFile(path)
		if code != 130 || !reflect.DeepEqual(before, after) || err != nil || string(data) != "plain" {
			t.Fatal(code, err)
		}
	case <-time.After(time.Second):
		t.Fatal("prompt did not stop")
	}
}
