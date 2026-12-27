package main

import (
	"fmt"
	"os"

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
		root.AddCommand(cmd)
	}
	return root
}
