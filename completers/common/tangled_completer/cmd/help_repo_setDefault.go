package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_repo_setDefaultCmd = &cobra.Command{
	Use:   "set-default",
	Short: "Choose which remote to use in this checkout",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_repo_setDefaultCmd).Standalone()

	help_repoCmd.AddCommand(help_repo_setDefaultCmd)
}
