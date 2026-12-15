package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var repo_help_collaborator_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a collaborator",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_help_collaborator_addCmd).Standalone()

	repo_help_collaboratorCmd.AddCommand(repo_help_collaborator_addCmd)
}
