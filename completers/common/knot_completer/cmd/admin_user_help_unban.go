package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var admin_user_help_unbanCmd = &cobra.Command{
	Use:   "unban",
	Short: "Unban an account",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_user_help_unbanCmd).Standalone()

	admin_user_helpCmd.AddCommand(admin_user_help_unbanCmd)
}
