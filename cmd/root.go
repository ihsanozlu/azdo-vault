package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:           "azdo-vault",
	Short:         "AzDO Vault is a cross-organization Azure DevOps backup & migration CLI.",
	SilenceUsage:  true,
	SilenceErrors: true, // Execute prints the error once, to stderr
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
