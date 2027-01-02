package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var patternsCmd = &cobra.Command{
	Use:   "patterns",
	Short: "List all diagnostic patterns",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(patternsCmd).Standalone()

	rootCmd.AddCommand(patternsCmd)
}
