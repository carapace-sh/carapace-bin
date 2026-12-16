package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pipeline_help_retryCmd = &cobra.Command{
	Use:   "retry",
	Short: "Run a pipeline again, or some of its workflows",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_help_retryCmd).Standalone()

	pipeline_helpCmd.AddCommand(pipeline_help_retryCmd)
}
