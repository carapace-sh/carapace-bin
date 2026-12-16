package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_gitCmd = &cobra.Command{
	Use:    "git",
	Short:  "Commands for git to run",
	Hidden: true,
	Run:    func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_gitCmd).Standalone()

	helpCmd.AddCommand(help_gitCmd)
}
