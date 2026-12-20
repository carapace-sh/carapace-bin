package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var admin_createInviteCodeCmd = &cobra.Command{
	Use:   "create-invite-code",
	Short: "Mint an invite code",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_createInviteCodeCmd).Standalone()

	admin_createInviteCodeCmd.Flags().BoolP("help", "h", false, "Print help")
	adminCmd.AddCommand(admin_createInviteCodeCmd)
}
