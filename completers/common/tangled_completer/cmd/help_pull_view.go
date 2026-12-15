package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pull_viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Show a pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pull_viewCmd).Standalone()

	help_pullCmd.AddCommand(help_pull_viewCmd)
}
