package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_issue_reopenCmd = &cobra.Command{
	Use:   "reopen",
	Short: "Reopen a closed issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_issue_reopenCmd).Standalone()

	help_issueCmd.AddCommand(help_issue_reopenCmd)
}
