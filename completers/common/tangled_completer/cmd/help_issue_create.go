package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_issue_createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_issue_createCmd).Standalone()

	help_issueCmd.AddCommand(help_issue_createCmd)
}
