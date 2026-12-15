package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pull_reopenCmd = &cobra.Command{
	Use:   "reopen",
	Short: "Reopen a closed pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pull_reopenCmd).Standalone()

	help_pullCmd.AddCommand(help_pull_reopenCmd)
}
