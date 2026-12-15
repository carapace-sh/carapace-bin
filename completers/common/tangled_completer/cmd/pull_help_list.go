package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pull_help_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List pull requests",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_help_listCmd).Standalone()

	pull_helpCmd.AddCommand(pull_help_listCmd)
}
