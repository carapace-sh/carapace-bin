package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var admin_member_help_addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add an account as a member",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_member_help_addCmd).Standalone()

	admin_member_helpCmd.AddCommand(admin_member_help_addCmd)
}
