package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_admin_member_removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a member",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_admin_member_removeCmd).Standalone()

	help_admin_memberCmd.AddCommand(help_admin_member_removeCmd)
}
