package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_secretCmd = &cobra.Command{
	Use:   "secret",
	Short: "Work with CI secrets",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_secretCmd).Standalone()

	helpCmd.AddCommand(help_secretCmd)
}
