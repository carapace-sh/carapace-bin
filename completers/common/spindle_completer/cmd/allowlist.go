package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var allowlistCmd = &cobra.Command{
	Use:   "allowlist",
	Short: "manage who this spindle runs ci for while admission is closed",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(allowlistCmd).Standalone()

	allowlistCmd.Flags().BoolP("help", "h", false, "show help")
	rootCmd.AddCommand(allowlistCmd)
}
