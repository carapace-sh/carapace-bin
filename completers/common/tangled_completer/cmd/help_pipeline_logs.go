package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pipeline_logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Stream a pipeline's logs until its workflows finish",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pipeline_logsCmd).Standalone()

	help_pipelineCmd.AddCommand(help_pipeline_logsCmd)
}
