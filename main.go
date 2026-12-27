package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

type request struct {
	out                     io.Writer
	operation, path, target string
	recursive, obfuscate    bool
}

var reported = errors.New("operation failed")

func execute(args []string, prompt promptFunc, out, diagnostics io.Writer) int {
	root := newRoot(func(r request) error {
		info, statErr := os.Lstat(r.path)
		if statErr == nil && info.IsDir() {
			if !r.recursive {
				return fmt.Errorf("%s: directory requires -r or --recursive\nUsage: seal %s -r <path>", r.path, r.operation)
			}
			return walk(r, prompt, diagnostics)
		}
		r.out = out
		prompt, wipe := oncePrompt(prompt)
		defer wipe()
		skip, err := process(r, prompt)
		changed, skipped, failed := 1, 0, 0
		if err != nil {
			fmt.Fprintf(diagnostics, "%s: %v\n", r.path, err)
			changed, failed = 0, 1
		} else if skip != "" {
			fmt.Fprintf(diagnostics, "%s: %s\n", r.path, skip)
			changed, skipped = 0, 1
		}
		fmt.Fprintf(diagnostics, "%d %sed, %d skipped, %d failed\n", changed, r.operation, skipped, failed)
		if err != nil {
			return reported
		}
		return nil
	})
	root.SetArgs(args)
	root.SetOut(out)
	root.SetErr(diagnostics)
	root.SilenceErrors = true
	if err := root.Execute(); err != nil {
		if err != reported {
			fmt.Fprintln(diagnostics, "Error:", err)
		}
		return 1
	}
	return 0
}

func main() {
	os.Exit(execute(os.Args[1:], terminalPrompt(os.Stdin, os.Stderr), os.Stdout, os.Stderr))
}

func newRoot(dispatch func(request) error) *cobra.Command {
	root := &cobra.Command{Use: "seal", Short: "Encrypt or decrypt files"}
	const warning = "WARNING: An interruption during a direct write can cause data loss."
	root.Long = "Encrypt or decrypt one regular file up to 256 MiB.\n\n" + warning
	root.Example = "  seal encrypt notes.txt\n  seal decrypt notes.txt"
	root.RunE = func(cmd *cobra.Command, args []string) error {
		cmd.Println("Usage: seal encrypt|decrypt [flags] <path>\nUse --help for instructions.")
		return nil
	}
	root.SilenceUsage = true
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return fmt.Errorf("%w\nUsage: seal encrypt|decrypt [flags] <path>", err)
	})
	root.CompletionOptions.DisableDefaultCmd = true
	for _, operation := range []string{"encrypt", "decrypt"} {
		r := request{operation: operation}
		cmd := &cobra.Command{
			Use:   operation + " [--] <path>",
			Short: operation + " a file",
			Args: func(c *cobra.Command, args []string) error {
				if err := cobra.ExactArgs(1)(c, args); err != nil {
					return fmt.Errorf("%w\nUsage: %s", err, c.UseLine())
				}
				return nil
			},
			RunE: func(cmd *cobra.Command, args []string) error {
				r.path = args[0]
				return dispatch(r)
			},
		}
		cmd.Flags().BoolVarP(&r.recursive, "recursive", "r", false, "Process directories recursively")
		if operation == "encrypt" {
			cmd.Flags().BoolVarP(&r.obfuscate, "obfuscate", "o", false, "Hide the filename")
		} else {
			cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
				message := err.Error()
				if strings.HasPrefix(message, "unknown shorthand flag: \x27o\x27") || message == "unknown flag: --obfuscate" {
					return fmt.Errorf("%w. Decryption restores the original filename automatically.\nUsage: seal decrypt [-r] [--] <path>", err)
				}
				return fmt.Errorf("%w\nUsage: seal decrypt [-r] [--] <path>", err)
			})
		}
		cmd.Long = cmd.Short + "\n\n" + warning
		cmd.Example = "  seal " + operation + " notes.txt\n  seal " + operation + " -- -notes.txt"
		root.AddCommand(cmd)
	}
	return root
}

func oncePrompt(prompt promptFunc) (promptFunc, func()) {
	var password []byte
	var err error
	var asked bool
	return func(encrypt bool) ([]byte, error) {
		if !asked {
			asked = true
			password, err = prompt(encrypt)
		}
		return password, err
	}, func() { clear(password) }
}

func walk(r request, prompt promptFunc, diagnostics io.Writer) error {
	prompt, wipe := oncePrompt(prompt)
	defer wipe()
	var changed, skipped, failed int
	err := filepath.WalkDir(r.path, func(path string, entry os.DirEntry, err error) error {
		if err == nil && entry.IsDir() {
			return nil
		}
		var skip string
		if err == nil {
			r.path = path
			skip, err = process(r, prompt)
		}
		switch {
		case err != nil:
			failed++
			fmt.Fprintf(diagnostics, "%s: %v\n", path, err)
		case skip != "":
			skipped++
			if skip == "multiple hard links" {
				fmt.Fprintf(diagnostics, "%s: %s\n", path, skip)
			}
		default:
			changed++
		}
		return nil
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(diagnostics, "%d %sed, %d skipped, %d failed\n", changed, r.operation, skipped, failed)
	if failed > 0 {
		return reported
	}
	return nil
}
