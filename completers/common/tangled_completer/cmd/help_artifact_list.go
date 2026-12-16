package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_artifact_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List artifacts, of the repository or of one tag",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_artifact_listCmd).Standalone()

	help_artifactCmd.AddCommand(help_artifact_listCmd)
}
