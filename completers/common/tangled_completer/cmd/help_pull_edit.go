package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pull_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the title or body of a pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pull_editCmd).Standalone()

	help_pullCmd.AddCommand(help_pull_editCmd)
}
