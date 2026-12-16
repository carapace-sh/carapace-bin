package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var repo_help_collaborator_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List collaborators, newest first",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_help_collaborator_listCmd).Standalone()

	repo_help_collaboratorCmd.AddCommand(repo_help_collaborator_listCmd)
}
