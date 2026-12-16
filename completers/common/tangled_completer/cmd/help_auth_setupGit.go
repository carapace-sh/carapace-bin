package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_auth_setupGitCmd = &cobra.Command{
	Use:   "setup-git",
	Short: "Configure git to push to this repository over HTTPS",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_auth_setupGitCmd).Standalone()

	help_authCmd.AddCommand(help_auth_setupGitCmd)
}
