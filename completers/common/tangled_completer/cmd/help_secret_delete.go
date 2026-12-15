package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_secret_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a secret",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_secret_deleteCmd).Standalone()

	help_secretCmd.AddCommand(help_secret_deleteCmd)
}
