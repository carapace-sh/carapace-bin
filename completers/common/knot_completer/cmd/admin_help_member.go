package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var admin_help_memberCmd = &cobra.Command{
	Use:   "member",
	Short: "Manage knot members",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_help_memberCmd).Standalone()

	admin_helpCmd.AddCommand(admin_help_memberCmd)
}
