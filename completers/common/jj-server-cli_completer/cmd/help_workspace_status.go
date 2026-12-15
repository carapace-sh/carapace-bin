package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_workspace_statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show server-tracked checkout and working-copy dirty status for a workspace",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_workspace_statusCmd).Standalone()

	help_workspaceCmd.AddCommand(help_workspace_statusCmd)
}
