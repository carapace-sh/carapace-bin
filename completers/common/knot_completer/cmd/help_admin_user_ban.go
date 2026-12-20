package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_admin_user_banCmd = &cobra.Command{
	Use:   "ban",
	Short: "Ban an account",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_admin_user_banCmd).Standalone()

	help_admin_userCmd.AddCommand(help_admin_user_banCmd)
}
