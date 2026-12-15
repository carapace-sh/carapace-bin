package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pipeline_logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Stream a pipeline's logs until its workflows finish",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_logsCmd).Standalone()

	pipeline_logsCmd.Flags().Bool("exit-status", false, "Exit with status 1 if any workflow didn't succeed")
	pipeline_logsCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pipeline_logsCmd.Flags().Bool("json", false, "Print each log frame as a line of JSON")
	pipeline_logsCmd.Flags().StringP("pipeline", "p", "", "Pipeline ID, as shown by `tangled pipeline list`")
	pipeline_logsCmd.Flags().BoolP("version", "V", false, "Print version")
	pipeline_logsCmd.MarkFlagRequired("pipeline")

	carapace.Gen(pipeline_logsCmd).FlagCompletion(carapace.ActionMap{
		"pipeline": tangled.ActionPipelines(),
	})

	carapace.Gen(pipeline_logsCmd).PositionalAnyCompletion(
		tangled.ActionWorkflows(),
	)

	pipelineCmd.AddCommand(pipeline_logsCmd)
}
