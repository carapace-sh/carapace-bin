package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var admin_memberCmd = &cobra.Command{
	Use:   "member",
	Short: "Manage knot members",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_memberCmd).Standalone()

	admin_memberCmd.Flags().BoolP("help", "h", false, "Print help")
	adminCmd.AddCommand(admin_memberCmd)
}
