package main

import (
	"bytes"
	"strings"
	"testing"
)

func check(t *testing.T, input string, want *request, diagnostic string) {
	t.Helper()
	var out, stderr bytes.Buffer
	var got []request
	cmd := newRoot(func(r request) error { got = append(got, r); return nil })
	cmd.SetOut(&stderr)
	cmd.SetErr(&stderr)
	cmd.SetArgs(strings.Fields(input))
	err := cmd.Execute()
	if want == nil {
		if err == nil || len(got) != 0 || out.Len() != 0 || !strings.Contains(strings.ToLower(stderr.String()), "usage") || !strings.Contains(stderr.String(), diagnostic) {
			t.Errorf("%s: %v %v stdout=%q stderr=%q", input, err, got, out.String(), stderr.String())
		}
	} else if err != nil || len(got) != 1 || got[0] != *want {
		t.Errorf("%s: %v %v", input, err, got)
	}
}

func TestPaths(t *testing.T) {
	check(t, "other", nil, "unknown command")
	for _, op := range []string{"encrypt", "decrypt"} {
		check(t, op, nil, "accepts 1 arg")
		check(t, op+" a b", nil, "accepts 1 arg")
		check(t, op+" notes.txt", &request{operation: op, path: "notes.txt"}, "")
		check(t, op+" -- -o", &request{operation: op, path: "-o"}, "")
	}
}

func TestFlags(t *testing.T) {
	for _, op := range []string{"encrypt", "decrypt"} {
		check(t, op+" -r .", &request{operation: op, path: ".", recursive: true}, "")
		check(t, op+" . --recursive", &request{operation: op, path: ".", recursive: true}, "")
		check(t, op+" --bad x", nil, "unknown flag")
	}
	for _, args := range []string{"-r docs -o", "--obfuscate docs --recursive", "-ro docs"} {
		check(t, "encrypt "+args, &request{operation: "encrypt", path: "docs", recursive: true, obfuscate: true}, "")
	}
	for _, args := range []string{"-o x", "x --obfuscate", "-ro x"} {
		check(t, "decrypt "+args, nil, "restores the original filename automatically")
	}
}
