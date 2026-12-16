package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help___generate_completionsCmd = &cobra.Command{
	Use:   "completions",
	Short: "Write a shell completion script into a directory",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help___generate_completionsCmd).Standalone()

	help___generateCmd.AddCommand(help___generate_completionsCmd)
}
