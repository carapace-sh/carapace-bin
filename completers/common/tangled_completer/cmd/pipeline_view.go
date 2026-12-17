package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pipeline_viewCmd = &cobra.Command{
	Use:     "view",
	Short:   "Show a pipeline and the status of its workflows",
	Aliases: []string{"show"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_viewCmd).Standalone()

	pipeline_viewCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pipeline_viewCmd.Flags().StringP("pipeline", "p", "", "Pipeline ID, as shown by `tangled pipeline list`")
	pipeline_viewCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pipeline_viewCmd.Flags().BoolP("version", "V", false, "Print version")
	pipeline_viewCmd.Flags().Bool("web", false, "Open it in the browser instead of printing it")
	pipeline_viewCmd.MarkFlagRequired("pipeline")

	carapace.Gen(pipeline_viewCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionPipelineTemplates(),
	})
	carapace.Gen(pipeline_viewCmd).FlagCompletion(carapace.ActionMap{
		"pipeline": tangled.ActionPipelines(),
	})
	pipelineCmd.AddCommand(pipeline_viewCmd)
}
