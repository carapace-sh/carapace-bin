package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pipeline_approveCmd = &cobra.Command{
	Use:   "approve",
	Short: "Approve a pipeline whose workflows are waiting for approval",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pipeline_approveCmd).Standalone()

	help_pipelineCmd.AddCommand(help_pipeline_approveCmd)
}
