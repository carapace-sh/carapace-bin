package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var issue_help_viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Show an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_help_viewCmd).Standalone()

	issue_helpCmd.AddCommand(issue_help_viewCmd)
}
