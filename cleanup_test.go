package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestConsent(t *testing.T) {
	ctx := context.Background()
	for _, line := range []string{"yes\n", "y\n", "no\n", "\n", "", "y"} {
		if confirmDeletion(ctx, strings.NewReader(line), io.Discard, 1) != (line == "yes\n" || line == "y\n") {

			t.Fatal(line)
		}
	}
}

func TestPartialDeletion(t *testing.T) {
	for _, op := range []string{"encrypt", "decrypt"} {
		t.Chdir(t.TempDir())
		var records []result
		for i := range 100 {
			path := fmt.Sprint(i)
			if op == "decrypt" {
				path += ".seal"
			}
			target, err := destination(path, op, "")
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range []string{path, target} {
				if err := os.WriteFile(file, nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if i >= 98 {
				continue
			}
			src, e := os.Lstat(path)
			if e != nil {
				t.Fatal(e)
			}
			dst, e := os.Lstat(target)
			if e != nil {
				t.Fatal(e)
			}
			records = append(records, result{snapshot{path, src}, snapshot{target, dst}})
		}
		ctx := context.Background()
		r := request{operation: op, record: &records, interrupt: &ctx, ops: &operations{input: strings.NewReader("yes\n")}}
		if op == "decrypt" {
			r.yes = true
		}
		deleted, failed := r.cleanup(io.Discard)
		entries, err := os.ReadDir(".")
		if deleted != 98 || failed != 0 || err != nil || len(entries) != 102 {
			t.Fatal(deleted, failed, len(entries), err)
		}
	}
}

func TestDeletionFailure(t *testing.T) {
	dir := t.TempDir()
	makeFile := func(name string) snapshot {
		path := dir + "/" + name
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return snapshot{path, info}
	}
	records := []result{{makeFile("a"), makeFile("b")}, {makeFile("c"), makeFile("d")}, {makeFile("e"), makeFile("f")}}
	if err := os.Truncate(records[0].source.path, 1); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(records[1].output.path); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	calls := 0
	r := request{yes: true, interrupt: &ctx, record: &records, ops: &operations{remove: func(string) error { calls++; return os.ErrPermission }}}
	if n, bad := r.cleanup(io.Discard); n != 0 || bad != 3 || calls != 1 {
		t.Fatal(n, bad, calls)
	}
}

type cancelInput struct{ cancel context.CancelFunc }

func (c cancelInput) Read([]byte) (int, error) { c.cancel(); return 0, io.EOF }

func TestCancelCleanup(t *testing.T) {
	for _, flag := range []string{"", "-y", "--yes"} {
		dir := t.TempDir()
		for _, file := range []string{"a", "b"} {
			if err := os.WriteFile(dir+"/"+file, nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
		ctx, cancel := context.WithCancel(context.Background())
		ops := operations{input: cancelInput{cancel}, remove: func(path string) error {
			err := os.Remove(path)
			cancel()
			return err
		}}
		args := []string{"encrypt", "-r", dir, "--jobs", "1"}
		want := "0 deleted"
		if flag != "" {
			args = append(args, flag)
			want = "1 deleted"
		}
		var log strings.Builder
		code := ops.execute(ctx, args, password, io.Discard, &log)
		cancel()
		if code != 130 || !strings.Contains(log.String(), "Interrupted. 2 encrypted") || !strings.Contains(log.String(), want) {
			t.Fatal(code, log.String())
		}
		if _, err := os.Stat(dir + "/b"); err != nil {
			t.Fatal(err)
		}
		_, err := os.Stat(dir + "/a")
		if flag == "" && err != nil || flag != "" && !os.IsNotExist(err) {
			t.Fatalf("first source after %q: %v", flag, err)
		}
	}
}
