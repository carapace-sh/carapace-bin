package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pipelineCmd = &cobra.Command{
	Use:   "pipeline",
	Short: "Work with CI pipelines: view statuses, tail logs and trigger new pipelines",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pipelineCmd).Standalone()

	helpCmd.AddCommand(help_pipelineCmd)
}
