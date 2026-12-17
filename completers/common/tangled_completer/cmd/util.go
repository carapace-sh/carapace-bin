package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var utilCmd = &cobra.Command{
	Use:   "util",
	Short: "Low-level utilities, handle with care",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(utilCmd).Standalone()

	utilCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	utilCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(utilCmd)
}
