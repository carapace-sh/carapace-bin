package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pipeline_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List pipelines, newest first",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pipeline_listCmd).Standalone()

	help_pipelineCmd.AddCommand(help_pipeline_listCmd)
}
