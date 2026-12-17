package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var auth_help_loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in through your PDS in the browser; run it again to add another account",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(auth_help_loginCmd).Standalone()

	auth_helpCmd.AddCommand(auth_help_loginCmd)
}
