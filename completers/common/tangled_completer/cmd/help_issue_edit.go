package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_issue_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the title or body of an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_issue_editCmd).Standalone()

	help_issueCmd.AddCommand(help_issue_editCmd)
}
