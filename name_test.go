package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCollision(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, strings.Repeat("0", 32))
	if err := os.Symlink("missing", existing); err != nil {
		t.Fatal(err)
	}
	raw := make([]byte, 32)
	raw[16] = 255
	got, err := randomTarget(dir, bytes.NewReader(raw))
	if err != nil || filepath.Base(got) != "ff"+strings.Repeat("0", 30) {
		t.Fatal(got, err)
	}
}
func TestObfuscate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	r := request{operation: "encrypt", path: path, obfuscate: true}
	if skip, err := process(r, password); skip != "" || err != nil {
		t.Fatal(skip, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || !regexp.MustCompile("^[a-f0-9]{32}$").MatchString(entries[0].Name()) {
		t.Fatal(entries, err)
	}
	r.path = filepath.Join(dir, entries[0].Name())
	if skip, err := process(r, nil); skip != "already encrypted" || err != nil {
		t.Fatal(skip, err)
	}
	if _, err := os.Stat(r.path); err != nil {
		t.Fatal(err)
	}
}
func TestRestore(t *testing.T) {
	for _, name := range []string{"notes.txt", "", "..", "../bad"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "manual")
		data, err := encodeNamed([]byte("hello"), []byte("test"), name)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		r := request{operation: "decrypt", path: path}
		target := path
		if name == "notes.txt" {
			target = filepath.Join(dir, name)
			if err = os.Mkdir(target, 0700); err != nil {
				t.Fatal(err)
			}
			if _, err = process(r, password); err == nil {
				t.Fatal("expected conflict")
			}
			got, e := os.ReadFile(path)
			if e != nil || !bytes.Equal(got, data) {
				t.Fatal("changed ciphertext", e)
			}
			if err = os.Remove(target); err != nil {
				t.Fatal(err)
			}
		}
		_, err = process(r, password)
		if strings.HasPrefix(name, "..") {
			got, e := os.ReadFile(path)
			if err == nil || e != nil || !bytes.Equal(got, data) {
				t.Fatal(name, err, e)
			}
			continue
		}
		got, e := os.ReadFile(target)
		if err != nil || e != nil || string(got) != "hello" {
			t.Fatal(name, err, e)
		}
	}
}
