package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_admin_memberCmd = &cobra.Command{
	Use:   "member",
	Short: "Manage knot members",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_admin_memberCmd).Standalone()

	help_adminCmd.AddCommand(help_admin_memberCmd)
}
