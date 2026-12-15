package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pull_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List pull requests",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pull_listCmd).Standalone()

	help_pullCmd.AddCommand(help_pull_listCmd)
}
