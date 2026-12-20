package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_admin_userCmd = &cobra.Command{
	Use:   "user",
	Short: "Manage anonymous users on the knot",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_admin_userCmd).Standalone()

	help_adminCmd.AddCommand(help_admin_userCmd)
}
