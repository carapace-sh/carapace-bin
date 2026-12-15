package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var repo_collaborator_help_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a collaborator",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_collaborator_help_addCmd).Standalone()

	repo_collaborator_helpCmd.AddCommand(repo_collaborator_help_addCmd)
}
