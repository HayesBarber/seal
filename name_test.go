package main

import (
	"bytes"
	"context"
	"github.com/creack/pty"
	"golang.org/x/sys/unix"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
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
	if err != nil || len(entries) != 2 || !regexp.MustCompile("^[a-f0-9]{32}$").MatchString(entries[0].Name()) {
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
		target := path + ".decrypted"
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
	_, err := processFile(r, password, func(from, to string, flags uint32) error { return os.ErrPermission })
	data, e := os.ReadFile(r.path)
	if err == nil || !strings.Contains(err.Error(), "publish") || e != nil || len(data) != 0 || out.Len() != 0 {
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
			if code != 130 || err != nil {
				t.Fatal(code, err)
			}
			if step == "write" && (len(files) != 1 || files[0].Name() != "plain" || out.Len() != 0 || !strings.Contains(log.String(), "0 encrypted")) {
				t.Fatal(files, log.String())
			}
			if step == "rename" && (len(files) != 2 || out.String() != files[0].Name()+"\n" || !strings.Contains(log.String(), "1 encrypted")) {
				t.Fatal(code, out.String(), log.String(), err)
			}
		})
	}
}

func TestInterruptedTree(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		testInterruptedTree(t, disabled)
	}
}

func testInterruptedTree(t *testing.T, disabled bool) {
	for _, fail := range []bool{false, true} {
		dir := t.TempDir()
		for _, name := range []string{"a", "b", "c", "d"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte("plain"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		master, slave, err := pty.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer master.Close()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		output := make(chan []byte, 1)
		go func() { data, _ := io.ReadAll(master); output <- data }()
		var writes atomic.Int32
		first := make(chan struct{})
		var published atomic.Int32
		second := make(chan struct{})
		ops := operations{
			write: func(f *os.File, b []byte, off int64) (int, error) {
				if off == 0 {
					switch writes.Add(1) {
					case 1:
					case 2:
						<-first
					default:
						<-second
					}
				}
				if published.Load() > 0 && !fail {
					cancel()
					if published.CompareAndSwap(1, 2) {
						close(second)
					}
				}
				return f.WriteAt(b, off)
			},
			rename: func(from, to string, flags uint32) error {
				if fail && published.Load() > 0 {
					cancel()
					close(second)
					return os.ErrPermission
				}
				err := unix.RenamexNp(from, to, flags)
				if published.Add(1) == 1 {
					close(first)
				}
				return err
			},
		}
		args := []string{"encrypt", "-ro", dir}
		if disabled {
			args = append(args, "--yes")
		} else {
			args = append(args, "-y")
		}
		if disabled {
			args = append(args, "--no-progress")
		}
		code := ops.execute(ctx, args, func(bool) ([]byte, error) { return []byte("pw"), nil }, io.Discard, slave)
		slave.Close()
		data := <-output
		log := string(data)
		summary := "Interrupted. 1 encrypted, 0 skipped, 0 failed"
		if fail {
			summary = "Interrupted. 1 encrypted, 0 skipped, 1 failed"
			if !strings.Contains(log, ": publish") {
				t.Fatal(log)
			}
		}
		if strings.Contains(log, "\r \r") != !disabled || strings.Contains(log, "\r|") != !disabled {
			t.Fatalf("disabled=%t: %q", disabled, log)
		}
		if code != 130 || writes.Load() != 4 || !strings.Contains(log, summary) || strings.Contains(log[strings.Index(log, summary):], "\r|") {
			t.Fatal(code, writes.Load(), log)
		}
	}
}

func TestDirectoryProgress(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a"), []byte("plain"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, disabled := range []bool{false, true} {
		for _, op := range []string{"encrypt", "decrypt"} {
			if op == "decrypt" {
				if err := os.Remove(filepath.Join(dir, "a")); err != nil {
					t.Fatal(err)
				}
			} else if disabled {
				if err := os.Remove(filepath.Join(dir, "a.seal")); err != nil {
					t.Fatal(err)
				}
			}
			master, slave, err := pty.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer master.Close()
			output := make(chan []byte, 1)
			go func() {
				data, _ := io.ReadAll(master)
				output <- data
			}()
			args := []string{op, "-r", dir}
			if disabled {
				args = append(args, "--no-progress")
			}
			prompt := func(bool) ([]byte, error) {
				io.WriteString(slave, "Password:\n")
				return []byte("pw"), nil
			}
			var out bytes.Buffer
			code := execute(args, prompt, &out, slave)
			slave.Close()
			log := string(<-output)
			if code != 0 || out.Len() != 0 || strings.Count(log, "Password:") != 1 ||
				!strings.Contains(log, "1 "+op+"ed, 0 skipped, 0 failed") {
				t.Fatalf("%s: %d %q", op, code, log)
			}
			if disabled {
				if strings.Contains(strings.ReplaceAll(log, "\r\n", "\n"), "\r") {
					t.Fatalf("unexpected spinner output: %q", log)
				}
			} else if !strings.Contains(log, "\r|") || !strings.Contains(log, "\r \r") {
				t.Fatalf("missing spinner output: %q", log)
			}
		}
	}
}

func TestDestination(t *testing.T) {
	for _, v := range []struct{ op, path, name, want string }{
		{"encrypt", "a.seal", "", "a.seal.seal"},
		{"decrypt", "a.seal.seal", "", "a.seal"},
		{"decrypt", "old", "", "old.decrypted"},
		{"decrypt", "dir/a.seal", "b", "dir/b"},
		{"decrypt", "dir/a", "../b", ""},
		{"decrypt", "dir/a", "..", ""},
	} {
		got, err := destination(v.path, v.op, v.name)
		if got != v.want || (err != nil) != (v.want == "") {
			t.Fatal(v, got, err)
		}
	}
}
