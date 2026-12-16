package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pipeline_help_viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Show a pipeline and the status of its workflows",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_help_viewCmd).Standalone()

	pipeline_helpCmd.AddCommand(pipeline_help_viewCmd)
}
