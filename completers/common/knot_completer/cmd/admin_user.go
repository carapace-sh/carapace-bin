package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var admin_userCmd = &cobra.Command{
	Use:   "user",
	Short: "Manage anonymous users on the knot",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(admin_userCmd).Standalone()

	admin_userCmd.Flags().BoolP("help", "h", false, "Print help")
	adminCmd.AddCommand(admin_userCmd)
}
