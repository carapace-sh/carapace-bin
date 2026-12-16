package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pipeline_help_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List pipelines, newest first",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_help_listCmd).Standalone()

	pipeline_helpCmd.AddCommand(pipeline_help_listCmd)
}
