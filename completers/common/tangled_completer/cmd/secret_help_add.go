package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var secret_help_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a secret",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(secret_help_addCmd).Standalone()

	secret_helpCmd.AddCommand(secret_help_addCmd)
}
