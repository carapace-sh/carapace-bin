package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_artifact_uploadCmd = &cobra.Command{
	Use:   "upload",
	Short: "Upload files and attach them to a tag",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_artifact_uploadCmd).Standalone()

	help_artifactCmd.AddCommand(help_artifact_uploadCmd)
}
