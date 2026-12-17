package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_auth_loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in through your PDS in the browser; run it again to add another account",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_auth_loginCmd).Standalone()

	help_authCmd.AddCommand(help_auth_loginCmd)
}
