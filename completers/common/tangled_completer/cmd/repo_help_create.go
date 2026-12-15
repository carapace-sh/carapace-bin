package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var repo_help_createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a repository on a knot",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_help_createCmd).Standalone()

	repo_helpCmd.AddCommand(repo_help_createCmd)
}
