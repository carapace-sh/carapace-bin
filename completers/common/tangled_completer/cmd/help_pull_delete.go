package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pull_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pull_deleteCmd).Standalone()

	help_pullCmd.AddCommand(help_pull_deleteCmd)
}
