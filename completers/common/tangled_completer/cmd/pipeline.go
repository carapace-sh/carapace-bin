package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pipelineCmd = &cobra.Command{
	Use:     "pipeline",
	Short:   "Work with CI pipelines: view statuses, tail logs and trigger new pipelines",
	Aliases: []string{"pipelines"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipelineCmd).Standalone()

	pipelineCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pipelineCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.AddCommand(pipelineCmd)
}
