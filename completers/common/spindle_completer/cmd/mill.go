package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var millCmd = &cobra.Command{
	Use:   "mill",
	Short: "mill host administration",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(millCmd).Standalone()

	millCmd.Flags().BoolP("help", "h", false, "show help")
	rootCmd.AddCommand(millCmd)
}
