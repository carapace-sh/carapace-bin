package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var adminCmd = &cobra.Command{
	Use:   "admin",
	Short: "Administer a running knot",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(adminCmd).Standalone()

	adminCmd.Flags().BoolP("help", "h", false, "Print help")
	rootCmd.AddCommand(adminCmd)
}
