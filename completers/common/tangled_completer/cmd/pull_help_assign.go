package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pull_help_assignCmd = &cobra.Command{
	Use:   "assign",
	Short: "Assign accounts to a pull request, or unassign them",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_help_assignCmd).Standalone()

	pull_helpCmd.AddCommand(pull_help_assignCmd)
}
