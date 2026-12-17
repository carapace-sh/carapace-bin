package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_issue_labelCmd = &cobra.Command{
	Use:   "label",
	Short: "Add or remove the labels of an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_issue_labelCmd).Standalone()

	help_issueCmd.AddCommand(help_issue_labelCmd)
}
