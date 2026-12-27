package main

import (
	"bytes"
	"context"
	"golang.org/x/sys/unix"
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
func TestRenameOutput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	if execute([]string{"encrypt", path, "-o"}, password, &out, &diag) != 0 || out.Len() != 33 {
		t.Fatal(out.String(), diag.String())
	}
	moved := filepath.Join(t.TempDir(), "moved")
	if err := os.Rename(filepath.Join(dir, strings.TrimSuffix(out.String(), "\n")), moved); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if execute([]string{"decrypt", moved}, password, &out, &diag) != 0 || out.String() != "file\n" {
		t.Fatal(out.String(), diag.String())
	}
	out.Reset()
	r := request{operation: "encrypt", path: filepath.Join(filepath.Dir(moved), "file"), obfuscate: true, out: &out}
	_, err := processFile(r, password, func(from, to string, flags uint32) error { return os.ErrExist })
	data, e := os.ReadFile(r.path)
	if err == nil || !strings.Contains(err.Error(), "contents encrypted") || e != nil || !bytes.HasPrefix(data, []byte(magic)) || out.Len() != 0 {
		t.Fatal(err, e, out.String())
	}
}

func TestInterruptedRename(t *testing.T) {
	for _, step := range []string{"write", "rename"} {
		t.Run(step, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "plain")
			if err := os.WriteFile(path, []byte("plain"), 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			ops := operations{}
			if step == "write" {
				ops.write = func(f *os.File, b []byte, off int64) (int, error) {
					n, err := f.WriteAt(b[:1], off)
					cancel()
					if err != nil {
						return n, err
					}
					m, err := f.WriteAt(b[1:], off+1)
					return n + m, err
				}
			} else {
				ops.rename = func(from, to string, flags uint32) error { cancel(); return unix.RenamexNp(from, to, flags) }
			}
			var out, log bytes.Buffer
			code := ops.execute(ctx, []string{"encrypt", "-o", path}, func(bool) ([]byte, error) { return []byte("pw"), nil }, &out, &log)
			files, err := os.ReadDir(dir)
			if code != 130 || err != nil || len(files) != 1 || files[0].Name() == "plain" || out.String() != files[0].Name()+"\n" || !strings.Contains(log.String(), "1 encrypted") {
				t.Fatal(code, out.String(), log.String(), err)
			}
		})
	}
}
