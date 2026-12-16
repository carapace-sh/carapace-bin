package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pipeline_triggerCmd = &cobra.Command{
	Use:   "trigger",
	Short: "Start the manual workflows on a commit",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pipeline_triggerCmd).Standalone()

	help_pipelineCmd.AddCommand(help_pipeline_triggerCmd)
}
