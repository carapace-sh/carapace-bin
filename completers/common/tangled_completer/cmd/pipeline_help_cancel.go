package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pipeline_help_cancelCmd = &cobra.Command{
	Use:   "cancel",
	Short: "Cancel a pipeline, or some of its workflows",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_help_cancelCmd).Standalone()

	pipeline_helpCmd.AddCommand(pipeline_help_cancelCmd)
}
