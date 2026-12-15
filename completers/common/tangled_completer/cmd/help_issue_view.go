package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_issue_viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Show an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_issue_viewCmd).Standalone()

	help_issueCmd.AddCommand(help_issue_viewCmd)
}
