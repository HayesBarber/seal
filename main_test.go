package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func check(t *testing.T, input string, want *request, diagnostic string) {
	t.Helper()
	var out, stderr bytes.Buffer
	var got []request
	cmd := newRoot(func(r request) error { got = append(got, r); return nil })
	cmd.SetOut(&out)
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

func TestHelp(t *testing.T) {
	for _, op := range []string{"", "encrypt", "decrypt"} {
		for _, flag := range []string{"-h", "--help", ""} {
			if flag == "" && op != "" {
				continue
			}
			var out, stderr bytes.Buffer
			cmd := newRoot(unavailable)
			cmd.SetOut(&out)
			cmd.SetErr(&stderr)
			cmd.SetArgs(strings.Fields(op + " " + flag))
			err := cmd.Execute()
			expected := []string{"Usage:", "--help"}
			if flag != "" {
				expected = append(expected, "Examples:", "data loss")
			}
			if op == "" {
				expected = append(expected, "encrypt", "decrypt")
			} else {
				expected = append(expected, "--recursive")
			}
			if err != nil || stderr.Len() != 0 || strings.Contains(out.String(), "--obfuscate") != (op == "encrypt") {
				t.Fatalf("%v %q %q", err, out.String(), stderr.String())
			}
			for _, s := range expected {
				if !strings.Contains(out.String(), s) {
					t.Errorf("missing %q in %q", s, out.String())
				}
			}
		}
	}
}

func TestUnavailable(t *testing.T) {
	path := t.TempDir() + "/notes"
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"encrypt", "decrypt"} {
		var out, stderr bytes.Buffer
		cmd := newRoot(unavailable)
		cmd.SetOut(&out)
		cmd.SetErr(&stderr)
		cmd.SetArgs([]string{op, path})
		err := cmd.Execute()
		data, readErr := os.ReadFile(path)
		if err == nil || out.Len() != 0 || stderr.String() != "Error: "+op+" is unavailable\n" || readErr != nil || string(data) != "original" {
			t.Errorf("%s: %v %q %q", op, err, out.String(), stderr.String())
		}
	}
}
