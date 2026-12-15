package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var repo_help_setDefaultCmd = &cobra.Command{
	Use:   "set-default",
	Short: "Choose which remote to use in this checkout",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_help_setDefaultCmd).Standalone()

	repo_helpCmd.AddCommand(repo_help_setDefaultCmd)
}
