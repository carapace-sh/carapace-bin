package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_repo_viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Show the repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_repo_viewCmd).Standalone()

	help_repoCmd.AddCommand(help_repo_viewCmd)
}
