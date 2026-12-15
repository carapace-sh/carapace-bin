package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pipeline_viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Show a pipeline and the status of its workflows",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pipeline_viewCmd).Standalone()

	help_pipelineCmd.AddCommand(help_pipeline_viewCmd)
}
