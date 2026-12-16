package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_git_credentialCmd = &cobra.Command{
	Use:   "credential",
	Short: "Act as a git credential helper that answers with a push token",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_git_credentialCmd).Standalone()

	help_gitCmd.AddCommand(help_git_credentialCmd)
}
