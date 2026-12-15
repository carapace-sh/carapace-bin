package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_issue_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_issue_deleteCmd).Standalone()

	help_issueCmd.AddCommand(help_issue_deleteCmd)
}
