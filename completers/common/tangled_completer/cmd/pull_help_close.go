package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pull_help_closeCmd = &cobra.Command{
	Use:   "close",
	Short: "Close a pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_help_closeCmd).Standalone()

	pull_helpCmd.AddCommand(pull_help_closeCmd)
}
