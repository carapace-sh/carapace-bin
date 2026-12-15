package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var issue_help_createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_help_createCmd).Standalone()

	issue_helpCmd.AddCommand(issue_help_createCmd)
}
