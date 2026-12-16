package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pull_help_mergeCmd = &cobra.Command{
	Use:   "merge",
	Short: "Merge a pull request into its target branch",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_help_mergeCmd).Standalone()

	pull_helpCmd.AddCommand(pull_help_mergeCmd)
}
