package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var __generate_help_completionsCmd = &cobra.Command{
	Use:   "completions",
	Short: "Write a shell completion script into a directory",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(__generate_help_completionsCmd).Standalone()

	__generate_helpCmd.AddCommand(__generate_help_completionsCmd)
}
