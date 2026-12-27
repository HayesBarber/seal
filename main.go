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
	root.CompletionOptions.DisableDefaultCmd = true
	for _, operation := range []string{"encrypt", "decrypt"} {
		r := request{operation: operation}
		cmd := &cobra.Command{
			Use:   operation + " [--] <path>",
			Short: operation + " a file (unavailable)",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				cmd.Root().SilenceUsage = true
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
					return fmt.Errorf("%w. Decryption restores the original filename automatically.", err)
				}
				return err
			})
		}
		root.AddCommand(cmd)
	}
	return root
}
