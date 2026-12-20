package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_admin_createInviteCodeCmd = &cobra.Command{
	Use:   "create-invite-code",
	Short: "Mint an invite code",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_admin_createInviteCodeCmd).Standalone()

	help_adminCmd.AddCommand(help_admin_createInviteCodeCmd)
}
