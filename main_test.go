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
			cmd := newRoot(nil)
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

func TestCommands(t *testing.T) {
	p := t.TempDir() + "/notes"
	original := []byte{0, 1, 255}
	if e := os.WriteFile(p, original, 0600); e != nil {
		t.Fatal(e)
	}
	run := func(args string, prompt promptFunc, code int, want string) {
		t.Helper()
		var out, stderr bytes.Buffer
		got := execute(append(strings.Fields(args), p), prompt, &out, &stderr)
		if got != code || out.Len() != 0 || !strings.Contains(stderr.String(), want) || (code != 0 && !strings.Contains(stderr.String(), p)) {
			t.Fatal(got, out.String(), stderr.String())
		}
	}
	checkBytes := func(want []byte) {
		got, e := os.ReadFile(p)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal(e, "file changed")
		}
	}
	run("decrypt", nil, 0, "1 skipped")
	run("encrypt -o", nil, 1, "1 failed")
	checkBytes(original)
	run("encrypt -r", password, 0, "1 encrypted")
	cipher, e := os.ReadFile(p)
	if e != nil || bytes.Equal(cipher, original) {
		t.Fatal(e)
	}
	run("encrypt", nil, 0, "1 skipped")
	run("decrypt", func(bool) ([]byte, error) { return []byte("bad"), nil }, 1, damaged.Error())
	checkBytes(cipher)
	run("decrypt", password, 0, "1 decrypted")
	checkBytes(original)
	if e = os.Truncate(p, limit+1); e != nil {
		t.Fatal(e)
	}
	run("encrypt", nil, 1, "268435457")
	p = t.TempDir()
	run("encrypt -r", nil, 1, "unavailable")
}
