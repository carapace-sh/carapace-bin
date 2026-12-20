package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Load and validate the configuration without starting the server",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_validateCmd).Standalone()

	helpCmd.AddCommand(help_validateCmd)
}
