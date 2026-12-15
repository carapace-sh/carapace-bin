package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pipeline_help_triggerCmd = &cobra.Command{
	Use:   "trigger",
	Short: "Start the manual workflows on a commit",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_help_triggerCmd).Standalone()

	pipeline_helpCmd.AddCommand(pipeline_help_triggerCmd)
}
