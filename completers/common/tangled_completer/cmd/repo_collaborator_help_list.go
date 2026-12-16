package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var repo_collaborator_help_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List collaborators, newest first",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_collaborator_help_listCmd).Standalone()

	repo_collaborator_helpCmd.AddCommand(repo_collaborator_help_listCmd)
}
