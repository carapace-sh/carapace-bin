package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var admin_help_createInviteCodeCmd = &cobra.Command{
	Use:   "create-invite-code",
	Short: "Mint an invite code",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_help_createInviteCodeCmd).Standalone()

	admin_helpCmd.AddCommand(admin_help_createInviteCodeCmd)
}
