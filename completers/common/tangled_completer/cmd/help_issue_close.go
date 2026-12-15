package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_issue_closeCmd = &cobra.Command{
	Use:   "close",
	Short: "Close an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_issue_closeCmd).Standalone()

	help_issueCmd.AddCommand(help_issue_closeCmd)
}
