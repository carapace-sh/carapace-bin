package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var pipeline_help_statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the latest pipeline on a branch",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_help_statusCmd).Standalone()

	pipeline_helpCmd.AddCommand(pipeline_help_statusCmd)
}
