package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pipeline_retryCmd = &cobra.Command{
	Use:     "retry",
	Short:   "Run a pipeline again, or some of its workflows",
	Aliases: []string{"rerun"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_retryCmd).Standalone()

	pipeline_retryCmd.Flags().Bool("failed", false, "Only the workflows that failed, timed out or were cancelled")
	pipeline_retryCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pipeline_retryCmd.Flags().BoolP("version", "V", false, "Print version")
	pipeline_retryCmd.Flags().StringSliceP("workflow", "w", nil, "Only this workflow, such as build.yml (can be repeated)")

	carapace.Gen(pipeline_retryCmd).PositionalCompletion(
		tangled.ActionPipelines(),
	)

	carapace.Gen(pipeline_retryCmd).FlagCompletion(carapace.ActionMap{
		"workflow": tangled.ActionWorkflows(),
	})
	pipelineCmd.AddCommand(pipeline_retryCmd)
}
