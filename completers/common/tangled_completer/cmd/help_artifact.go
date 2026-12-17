package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_artifactCmd = &cobra.Command{
	Use:   "artifact",
	Short: "Upload or delete release artifacts",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_artifactCmd).Standalone()

	helpCmd.AddCommand(help_artifactCmd)
}
