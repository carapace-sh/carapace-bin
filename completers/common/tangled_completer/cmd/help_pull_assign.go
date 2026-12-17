package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pull_assignCmd = &cobra.Command{
	Use:   "assign",
	Short: "Assign accounts to a pull request, or unassign them",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pull_assignCmd).Standalone()

	help_pullCmd.AddCommand(help_pull_assignCmd)
}
