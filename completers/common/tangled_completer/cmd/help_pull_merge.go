package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pull_mergeCmd = &cobra.Command{
	Use:   "merge",
	Short: "Merge a pull request into its target branch",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pull_mergeCmd).Standalone()

	help_pullCmd.AddCommand(help_pull_mergeCmd)
}
