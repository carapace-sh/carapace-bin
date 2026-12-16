package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pull_createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a pull request from a commit",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pull_createCmd).Standalone()

	help_pullCmd.AddCommand(help_pull_createCmd)
}
