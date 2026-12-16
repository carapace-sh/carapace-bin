package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_pipeline_statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the latest pipeline on a branch",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_pipeline_statusCmd).Standalone()

	help_pipelineCmd.AddCommand(help_pipeline_statusCmd)
}
