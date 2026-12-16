package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var artifact_help_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List artifacts, of the repository or of one tag",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(artifact_help_listCmd).Standalone()

	artifact_helpCmd.AddCommand(artifact_help_listCmd)
}
