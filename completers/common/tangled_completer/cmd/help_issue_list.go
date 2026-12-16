package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_issue_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List issues",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_issue_listCmd).Standalone()

	help_issueCmd.AddCommand(help_issue_listCmd)
}
