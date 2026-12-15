package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pull_help_viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Show a pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_help_viewCmd).Standalone()

	pull_helpCmd.AddCommand(pull_help_viewCmd)
}
