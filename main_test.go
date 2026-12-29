package main

import (
	"bytes"
	"io"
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
		for _, args := range []string{" -y a", " a -y", " --yes a", " a --yes"} {
			check(t, op+args, &request{operation: op, path: "a", yes: true}, "")
		}
		for _, args := range []string{" --no-progress -r .", " . -r --no-progress"} {
			check(t, op+args, &request{operation: op, path: ".", recursive: true, noProgress: true}, "")
		}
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
				expected = append(expected, "Examples:")
			}
			if op == "" {
				expected = append(expected, "encrypt", "decrypt")
			} else {
				expected = append(expected, "--recursive", "--no-progress", "Hide the directory spinner", "--jobs", "256 MiB for scrypt per command", "default")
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
		if got != code || (out.Len() != 0 && out.String() != "notes.seal\n" && out.String() != "notes\n") || !strings.Contains(stderr.String(), want) || (code != 0 && !strings.Contains(stderr.String(), p)) {
			t.Fatal(got, out.String(), stderr.String())
		}
	}
	checkBytes := func(want []byte) {
		got, e := os.ReadFile(p)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal(e, "file changed")
		}
	}
	run("decrypt --no-progress", nil, 0, "1 skipped")
	checkBytes(original)
	run("encrypt -ry", password, 0, "1 encrypted")
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	p += ".seal"
	cipher, e := os.ReadFile(p)
	if e != nil || bytes.Equal(cipher, original) {
		t.Fatal(e)
	}
	run("encrypt", nil, 0, "1 skipped")
	run("decrypt", func(bool) ([]byte, error) { return []byte("bad"), nil }, 1, damaged.Error())
	checkBytes(cipher)
	run("decrypt --yes", password, 0, "1 decrypted")
	p = strings.TrimSuffix(p, ".seal")
	checkBytes(original)
	p = t.TempDir()
	run("encrypt", nil, 1, "requires -r")
}

func TestDisabledSpinner(t *testing.T) {
	spin := spinner(os.Stderr, true)
	spin(true)
	spin(false)
}

func TestTree(t *testing.T) {
	t.Chdir(t.TempDir())
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.Mkdir(".git", 0700))
	must(os.WriteFile(".git/.hidden", []byte("notes"), 0600))
	must(os.Symlink(".git", "link"))
	must(os.WriteFile("a", nil, 0600))
	must(os.Link("a", "b"))
	for _, op := range []string{"encrypt", "decrypt"} {
		var out, log bytes.Buffer
		if execute([]string{op, "."}, nil, &out, &log) != 1 || !strings.Contains(log.String(), "Usage") {
			t.Fatal(log.String())
		}
		if op == "decrypt" {
			must(os.Remove(".git/.hidden"))
		}
		args := []string{op, "--recursive", "."}
		if op == "encrypt" {
			args = append(args, "-o")
		}
		log.Reset()
		if execute(args, func(bool) ([]byte, error) { return []byte("pw"), nil }, &out, &log) != 0 || out.Len() != 0 || strings.Count(log.String(), "multiple hard links") != 2 || strings.Contains(log.String(), "\r") {
			t.Fatal(log.String())
		}
		entries, err := os.ReadDir(".git")
		must(err)
		if len(entries) != 2 {
			t.Fatal(entries)
		}
	}
}

func TestMixedTree(t *testing.T) {
	t.Chdir(t.TempDir())
	put := func(path string, data []byte) {
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	put("taken", nil)
	var log bytes.Buffer
	if execute([]string{"decrypt", "-r", "."}, nil, nil, &log) != 0 || !strings.Contains(log.String(), "1 skipped") {
		t.Fatal(log.String())
	}
	put("broken", []byte("SEAL"))
	put("big.seal", []byte("SEAL"))
	put("big", nil)
	put(".seal-tmp-0123456789abcdef0123456789abcdef", nil)
	put("valid", []byte("ok"))
	calls := 0
	prompt := func(bool) ([]byte, error) { calls++; return []byte("pw"), nil }
	if execute([]string{"encrypt", "-r", "."}, prompt, nil, &log) != 1 || calls != 1 || !strings.Contains(log.String(), "already exists") || !strings.Contains(log.String(), "2 encrypted, 0 skipped, 3 failed") {
		t.Fatal(log.String())
	}
	mustRemove := func(path string) {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	mustRemove("valid")
	mustRemove("taken")
	put("taken", nil)
	mustRemove("big.seal")
	mustRemove("big")
	for path, password := range map[string]string{"another": "other", "conflict": "pw"} {
		data, err := encodeNamed(nil, []byte(password), "taken")
		if err != nil {
			t.Fatal(err)
		}
		put(path, data)
	}
	log.Reset()
	if execute([]string{"decrypt", "-r", "."}, prompt, nil, &log) != 1 || calls != 2 || !strings.Contains(log.String(), "already exists") || !strings.Contains(log.String(), "1 decrypted, 1 skipped, 4 failed") {
		t.Fatal(log.String())
	}
}

func TestJobs(t *testing.T) {
	for _, op := range []string{"encrypt", "decrypt"} {
		for _, v := range []string{"", "0", "-1", "bad", "999999999999999999999999"} {
			check(t, op+" -r . --jobs "+v, nil, "jobs")
		}
		check(t, op+" --jobs 1 file", &request{operation: op, path: "file", jobs: 1}, "")
		check(t, op+" -r . --jobs 04", &request{operation: op, path: ".", recursive: true, jobs: 4}, "")
	}
}

func TestParallelRecovery(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"one", "two", "three"} {
		if err := os.WriteFile(dir+"/"+name, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var log bytes.Buffer
	if execute([]string{"encrypt", "-roy", dir}, password, io.Discard, &log) != 0 || !strings.Contains(log.String(), "3 encrypted, 0 skipped, 0 failed, 3 deleted") {
		t.Fatal(log.String())
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 3 {
		t.Fatal(files, err)
	}
	isolated := t.TempDir()
	single := isolated + "/copy"
	if err := os.Rename(dir+"/"+files[0].Name(), single); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if execute([]string{"decrypt", single, "--jobs", "4", "-y"}, password, &output, &log) != 0 {
		t.Fatal(log.String())
	}
	name := strings.TrimSpace(output.String())
	if name != "one" && name != "two" && name != "three" {
		t.Fatal(name)
	}
	if data, err := os.ReadFile(isolated + "/" + name); err != nil || string(data) != name {
		t.Fatal(err, string(data))
	}
	if err := os.WriteFile(dir+"/bad", []byte("SEAL"), 0600); err != nil {
		t.Fatal(err)
	}
	log.Reset()
	if execute([]string{"decrypt", "-ry", dir, "--jobs", "2"}, password, io.Discard, &log) != 1 || !strings.Contains(log.String(), "2 decrypted, 0 skipped, 1 failed, 2 deleted") {
		t.Fatal(log.String())
	}
	for _, other := range []string{"one", "two", "three", "bad"} {
		if other == name {
			continue
		}
		want := other
		if other == "bad" {
			want = "SEAL"
		}
		if data, err := os.ReadFile(dir + "/" + other); err != nil || string(data) != want {
			t.Fatal(other, err, string(data))
		}
	}
}
