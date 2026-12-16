package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var issue_help_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List issues",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_help_listCmd).Standalone()

	issue_helpCmd.AddCommand(issue_help_listCmd)
}
