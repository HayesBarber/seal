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
