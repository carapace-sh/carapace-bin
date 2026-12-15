package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var repo_collaboratorCmd = &cobra.Command{
	Use:     "collaborator",
	Short:   "Work with the collaborators of the repository",
	Aliases: []string{"collab", "collaborators"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_collaboratorCmd).Standalone()

	repo_collaboratorCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	repo_collaboratorCmd.Flags().BoolP("version", "V", false, "Print version")
	repoCmd.AddCommand(repo_collaboratorCmd)
}
