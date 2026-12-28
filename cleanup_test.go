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
