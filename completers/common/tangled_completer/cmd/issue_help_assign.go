package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var issue_help_assignCmd = &cobra.Command{
	Use:   "assign",
	Short: "Assign accounts to an issue, or unassign them",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_help_assignCmd).Standalone()

	issue_helpCmd.AddCommand(issue_help_assignCmd)
}
