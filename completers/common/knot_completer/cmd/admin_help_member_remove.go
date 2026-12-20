package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var admin_help_member_removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a member",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_help_member_removeCmd).Standalone()

	admin_help_memberCmd.AddCommand(admin_help_member_removeCmd)
}
