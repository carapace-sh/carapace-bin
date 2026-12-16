package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var issue_help_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the title or body of an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_help_editCmd).Standalone()

	issue_helpCmd.AddCommand(issue_help_editCmd)
}
