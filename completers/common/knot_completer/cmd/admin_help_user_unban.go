package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var admin_help_user_unbanCmd = &cobra.Command{
	Use:   "unban",
	Short: "Unban an account",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_help_user_unbanCmd).Standalone()

	admin_help_userCmd.AddCommand(admin_help_user_unbanCmd)
}
