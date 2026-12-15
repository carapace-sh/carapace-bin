package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pipeline_help_approveCmd = &cobra.Command{
	Use:   "approve",
	Short: "Approve a pipeline whose workflows are waiting for approval",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_help_approveCmd).Standalone()

	pipeline_helpCmd.AddCommand(pipeline_help_approveCmd)
}
