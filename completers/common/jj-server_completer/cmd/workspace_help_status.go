package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var workspace_help_statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show server-tracked checkout and working-copy dirty status for a workspace",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workspace_help_statusCmd).Standalone()

	workspace_helpCmd.AddCommand(workspace_help_statusCmd)
}
