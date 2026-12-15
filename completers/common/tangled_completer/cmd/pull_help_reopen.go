package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pull_help_reopenCmd = &cobra.Command{
	Use:   "reopen",
	Short: "Reopen a closed pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_help_reopenCmd).Standalone()

	pull_helpCmd.AddCommand(pull_help_reopenCmd)
}
