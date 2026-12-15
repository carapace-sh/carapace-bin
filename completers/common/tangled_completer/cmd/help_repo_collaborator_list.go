package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_repo_collaborator_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List collaborators, newest first",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_repo_collaborator_listCmd).Standalone()

	help_repo_collaboratorCmd.AddCommand(help_repo_collaborator_listCmd)
}
