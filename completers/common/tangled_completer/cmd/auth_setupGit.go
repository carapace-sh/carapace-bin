package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var auth_setupGitCmd = &cobra.Command{
	Use:   "setup-git",
	Short: "Configure git to push to this repository over HTTPS",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(auth_setupGitCmd).Standalone()

	auth_setupGitCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	auth_setupGitCmd.Flags().BoolP("version", "V", false, "Print version")
	authCmd.AddCommand(auth_setupGitCmd)
}
