package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pipeline_approveCmd = &cobra.Command{
	Use:   "approve",
	Short: "Approve a pipeline whose workflows are waiting for approval",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_approveCmd).Standalone()

	pipeline_approveCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pipeline_approveCmd.Flags().StringP("pipeline", "p", "", "Pipeline ID, as shown by `tangled pipeline list`")
	pipeline_approveCmd.Flags().BoolP("version", "V", false, "Print version")
	pipeline_approveCmd.MarkFlagRequired("pipeline")

	carapace.Gen(pipeline_approveCmd).FlagCompletion(carapace.ActionMap{
		"pipeline": tangled.ActionPipelines(),
	})
	pipelineCmd.AddCommand(pipeline_approveCmd)
}
