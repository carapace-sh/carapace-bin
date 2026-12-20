package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var admin_user_help_banCmd = &cobra.Command{
	Use:   "ban",
	Short: "Ban an account",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_user_help_banCmd).Standalone()

	admin_user_helpCmd.AddCommand(admin_user_help_banCmd)
}
