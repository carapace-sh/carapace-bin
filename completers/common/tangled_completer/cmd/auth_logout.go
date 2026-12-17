package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var auth_logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Log out and delete the session from this machine",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(auth_logoutCmd).Standalone()

	auth_logoutCmd.Flags().Bool("all", false, "Log out of all logged in accounts")
	auth_logoutCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	auth_logoutCmd.Flags().BoolP("version", "V", false, "Print version")
	authCmd.AddCommand(auth_logoutCmd)
}
