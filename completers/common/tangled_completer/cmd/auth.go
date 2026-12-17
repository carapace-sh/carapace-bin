package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Log in to your accounts, manage several accounts and set up git credential helpers",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(authCmd).Standalone()

	authCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	authCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(authCmd)
}
