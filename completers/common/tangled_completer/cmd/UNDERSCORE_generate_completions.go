package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var __generate_completionsCmd = &cobra.Command{
	Use:   "completions",
	Short: "Write a shell completion script into a directory",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(__generate_completionsCmd).Standalone()

	__generate_completionsCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	__generate_completionsCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(__generate_completionsCmd).PositionalCompletion(
		carapace.ActionValues("bash", "elvish", "fish", "powershell", "zsh"),
		carapace.ActionFiles(),
	)

	__generateCmd.AddCommand(__generate_completionsCmd)
}
