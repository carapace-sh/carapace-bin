package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pipeline_cancelCmd = &cobra.Command{
	Use:   "cancel",
	Short: "Cancel a pipeline, or some of its workflows",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_cancelCmd).Standalone()

	pipeline_cancelCmd.Flags().BoolP("help", "h", false, "Print help")
	pipeline_cancelCmd.Flags().BoolP("version", "V", false, "Print version")
	pipeline_cancelCmd.Flags().StringSliceP("workflow", "w", nil, "Only this workflow, such as build.yml (can be repeated)")

	carapace.Gen(pipeline_cancelCmd).PositionalCompletion(
		tangled.ActionPipelines(),
	)

	carapace.Gen(pipeline_cancelCmd).FlagCompletion(carapace.ActionMap{
		"workflow": tangled.ActionWorkflows(),
	})
	pipelineCmd.AddCommand(pipeline_cancelCmd)
}
