package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_admin_member_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add an account as a member",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_admin_member_addCmd).Standalone()

	help_admin_memberCmd.AddCommand(help_admin_member_addCmd)
}
