package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

type request struct {
	operation, path      string
	recursive, obfuscate bool
}

func unavailable(r request) error {
	return fmt.Errorf("%s is unavailable", r.operation)
}

func main() {
	if err := newRoot(unavailable).Execute(); err != nil {
		os.Exit(1)
	}
}

func newRoot(dispatch func(request) error) *cobra.Command {
	root := &cobra.Command{Use: "seal", Short: "Encrypt or decrypt files"}
	const warning = "WARNING: An interruption during a direct write can cause data loss."
	root.Long = "Encryption and decryption are unavailable.\n\n" + warning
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
			Short: operation + " a file (unavailable)",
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
		cmd.Flags().BoolVarP(&r.recursive, "recursive", "r", false, "Process directories recursively (unavailable)")
		if operation == "encrypt" {
			cmd.Flags().BoolVarP(&r.obfuscate, "obfuscate", "o", false, "Hide filenames (unavailable)")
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
		cmd.Example = "  seal " + operation + " notes.txt\n  seal " + operation + " -r docs"
		root.AddCommand(cmd)
	}
	return root
}
