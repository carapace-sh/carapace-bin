package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_repo_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the description, website, spindle or topics of the repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_repo_editCmd).Standalone()

	help_repoCmd.AddCommand(help_repo_editCmd)
}
