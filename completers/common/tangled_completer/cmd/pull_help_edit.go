package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pull_help_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the title or body of a pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_help_editCmd).Standalone()

	pull_helpCmd.AddCommand(pull_help_editCmd)
}
