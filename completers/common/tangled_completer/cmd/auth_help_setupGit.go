package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var auth_help_setupGitCmd = &cobra.Command{
	Use:   "setup-git",
	Short: "Configure git to push to this repository over HTTPS",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(auth_help_setupGitCmd).Standalone()

	auth_helpCmd.AddCommand(auth_help_setupGitCmd)
}
