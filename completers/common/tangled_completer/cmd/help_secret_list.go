package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_secret_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List secret keys, never their values",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_secret_listCmd).Standalone()

	help_secretCmd.AddCommand(help_secret_listCmd)
}
