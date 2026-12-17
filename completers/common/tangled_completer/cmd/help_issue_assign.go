package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_issue_assignCmd = &cobra.Command{
	Use:   "assign",
	Short: "Assign accounts to an issue, or unassign them",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_issue_assignCmd).Standalone()

	help_issueCmd.AddCommand(help_issue_assignCmd)
}
