package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var repo_help_viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Show the repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_help_viewCmd).Standalone()

	repo_helpCmd.AddCommand(repo_help_viewCmd)
}
