package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var issue_help_reopenCmd = &cobra.Command{
	Use:   "reopen",
	Short: "Reopen a closed issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_help_reopenCmd).Standalone()

	issue_helpCmd.AddCommand(issue_help_reopenCmd)
}
