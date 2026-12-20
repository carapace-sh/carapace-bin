package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Load and validate the configuration without starting the server",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(validateCmd).Standalone()

	validateCmd.Flags().Bool("config-only", false, "Skip runtime environment checks (paths, permissions) and only validate the configuration itself")
	validateCmd.Flags().BoolP("help", "h", false, "Print help")
	rootCmd.AddCommand(validateCmd)
}
