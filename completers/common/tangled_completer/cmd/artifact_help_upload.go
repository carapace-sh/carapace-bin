package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var artifact_help_uploadCmd = &cobra.Command{
	Use:   "upload",
	Short: "Upload files and attach them to a tag",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(artifact_help_uploadCmd).Standalone()

	artifact_helpCmd.AddCommand(artifact_help_uploadCmd)
}
