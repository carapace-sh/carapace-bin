package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var secret_help_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a secret",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(secret_help_deleteCmd).Standalone()

	secret_helpCmd.AddCommand(secret_help_deleteCmd)
}
