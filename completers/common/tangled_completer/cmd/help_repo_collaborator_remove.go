package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_repo_collaborator_removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a collaborator",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_repo_collaborator_removeCmd).Standalone()

	help_repo_collaboratorCmd.AddCommand(help_repo_collaborator_removeCmd)
}
