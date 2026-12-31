package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:     "login",
	GroupID: "configuration",
	Short:   "Sign in to your account",
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(loginCmd).Standalone()

	loginCmd.Flags().Bool("no-browser", false, "Print the sign-in URL and paste the authorization code instead of opening a browser")
	loginCmd.Flags().Bool("status", false, "Check current authentication status and exit (0 if signed in, 1 otherwise)")

	rootCmd.AddCommand(loginCmd)
}
