package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var repo_help_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete the repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_help_deleteCmd).Standalone()

	repo_helpCmd.AddCommand(repo_help_deleteCmd)
}
