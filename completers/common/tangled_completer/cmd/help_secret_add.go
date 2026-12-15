package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_secret_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a secret",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_secret_addCmd).Standalone()

	help_secretCmd.AddCommand(help_secret_addCmd)
}
