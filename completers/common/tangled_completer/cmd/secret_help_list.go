package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var secret_help_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List secret keys, never their values",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(secret_help_listCmd).Standalone()

	secret_helpCmd.AddCommand(secret_help_listCmd)
}
