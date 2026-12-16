package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var repo_help_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the description, website, spindle or topics of the repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_help_editCmd).Standalone()

	repo_helpCmd.AddCommand(repo_help_editCmd)
}
