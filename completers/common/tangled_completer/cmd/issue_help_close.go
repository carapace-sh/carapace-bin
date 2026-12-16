package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var issue_help_closeCmd = &cobra.Command{
	Use:   "close",
	Short: "Close an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_help_closeCmd).Standalone()

	issue_helpCmd.AddCommand(issue_help_closeCmd)
}
