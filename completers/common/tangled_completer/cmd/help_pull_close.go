package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pull_closeCmd = &cobra.Command{
	Use:   "close",
	Short: "Close a pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pull_closeCmd).Standalone()

	help_pullCmd.AddCommand(help_pull_closeCmd)
}
