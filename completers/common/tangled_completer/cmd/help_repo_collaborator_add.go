package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_repo_collaborator_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a collaborator",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_repo_collaborator_addCmd).Standalone()

	help_repo_collaboratorCmd.AddCommand(help_repo_collaborator_addCmd)
}
