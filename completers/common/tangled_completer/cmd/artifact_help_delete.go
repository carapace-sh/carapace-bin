package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var artifact_help_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete an artifact",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(artifact_help_deleteCmd).Standalone()

	artifact_helpCmd.AddCommand(artifact_help_deleteCmd)
}
