package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var git_help_credentialCmd = &cobra.Command{
	Use:   "credential",
	Short: "Act as a git credential helper that answers with a push token",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(git_help_credentialCmd).Standalone()

	git_helpCmd.AddCommand(git_help_credentialCmd)
}
