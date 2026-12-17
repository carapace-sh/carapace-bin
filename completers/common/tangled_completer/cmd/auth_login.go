package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var auth_loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Log in through your PDS in the browser; run it again to add another account",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(auth_loginCmd).Standalone()

	auth_loginCmd.Flags().String("auth-factor", "", "Two-factor code, if your PDS asks for one; only valid with `--password`")
	auth_loginCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	auth_loginCmd.Flags().Bool("no-browser", false, "Print the login link instead of opening a browser")
	auth_loginCmd.Flags().Bool("no-switch", false, "Add the account, but don't make it the default")
	auth_loginCmd.Flags().StringP("password", "p", "", "Log in with the account's password instead of OAuth")
	auth_loginCmd.Flags().BoolP("version", "V", false, "Print version")
	authCmd.AddCommand(auth_loginCmd)
}
