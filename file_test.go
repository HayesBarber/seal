package main

import (
	"io"
	"os"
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
func TestLarge(t *testing.T) {
	path := t.TempDir() + "/big"
	const size = 256<<20 + 1
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, size); err != nil {
		t.Fatal(err)
	}
	ops := operations{write: func(f *os.File, b []byte, off int64) (int, error) {
		if len(b) > chunk+512 {
			t.Fatal(len(b))
		}
		return f.WriteAt(b, off)
	}}
	r := request{path: path, operation: "encrypt", ops: &ops}
	if _, err := process(r, password); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".original"); err != nil {
		t.Fatal(err)
	}
	r.path += ".seal"
	r.operation = "decrypt"
	if _, err := process(r, password); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	buf := make([]byte, chunk)
	var total int64
	for {
		n, err := f.Read(buf)
		total += int64(n)
		for _, v := range buf[:n] {
			if v != 0 {
				t.Fatal("wrong byte")
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if total != size {
		t.Fatal(total)
	}
}

func TestWriteFailure(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/a"
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	ops := operations{write: func(*os.File, []byte, int64) (int, error) { return 0, io.ErrShortWrite }}
	if _, err := process(request{operation: "encrypt", path: path, ops: &ops}, password); err == nil {
		t.Fatal("expected failure")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "a" {
		t.Fatal(entries, err)
	}
}

func TestPreparedInputCleanup(t *testing.T) {
	path := t.TempDir() + "/file"
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	r := request{operation: "encrypt", path: path}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, skip, err := selectInput(request{operation: "decrypt"}, f); err != nil || skip == "" {
		t.Fatal(skip, err)
	}
	_, err = process(r, func(confirm bool) ([]byte, error) {
		if !confirm {
			t.Fatal("missing confirmation")
		}
		return nil, os.ErrPermission
	})
	if err != os.ErrPermission {
		t.Fatal(err)
	}
}
