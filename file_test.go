package main

import (
	"os"
	"strings"
	"testing"
)

func password(bool) ([]byte, error) { return []byte("test"), nil }
func TestSelection(t *testing.T) {
	p := t.TempDir() + "/file"
	if err := os.WriteFile(p, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(p, p+"sym"); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(p, p+"hard"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{p + "sym", p} {
		if skip, e := process(request{operation: "encrypt", path: path}, nil); skip == "" || e != nil {
			t.Fatal(skip, e)
		}
	}
}
func TestLimit(t *testing.T) {
	p := t.TempDir() + "/file"
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	before, _ := f.Stat()
	r := request{operation: "encrypt", path: p}
	if e = f.Truncate(limit + 1); e != nil {
		t.Fatal(e)
	}
	if _, e = process(r, nil); e == nil || !strings.Contains(e.Error(), "268435457") {
		t.Fatal(e)
	}
	if e = f.Truncate(limit); e != nil {
		t.Fatal(e)
	}
	if _, e = process(r, password); e != nil {
		t.Fatal(e)
	}
	if skip, e := process(r, nil); skip == "" || e != nil {
		t.Fatal(skip, e)
	}
	r.operation = "decrypt"
	if _, e = process(r, password); e != nil {
		t.Fatal(e)
	}
	after, e := os.Stat(p)
	if e != nil || !os.SameFile(before, after) || after.Size() != limit {
		t.Fatal(after, e)
	}
	if skip, e := process(r, nil); skip == "" || e != nil {
		t.Fatal(skip, e)
	}
}
