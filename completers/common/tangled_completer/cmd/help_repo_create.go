package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_repo_createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a repository on a knot",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_repo_createCmd).Standalone()

	help_repoCmd.AddCommand(help_repo_createCmd)
}
