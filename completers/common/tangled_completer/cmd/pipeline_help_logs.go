package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pipeline_help_logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Stream a pipeline's logs until its workflows finish",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_help_logsCmd).Standalone()

	pipeline_helpCmd.AddCommand(pipeline_help_logsCmd)
}
