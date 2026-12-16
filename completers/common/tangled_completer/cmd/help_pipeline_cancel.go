package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pipeline_cancelCmd = &cobra.Command{
	Use:   "cancel",
	Short: "Cancel a pipeline, or some of its workflows",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pipeline_cancelCmd).Standalone()

	help_pipelineCmd.AddCommand(help_pipeline_cancelCmd)
}
