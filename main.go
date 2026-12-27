package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	if err := newRoot().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRoot() *cobra.Command {
	root := &cobra.Command{Use: "seal", Short: "Encrypt or decrypt files"}
	root.CompletionOptions.DisableDefaultCmd = true
	return root
}
