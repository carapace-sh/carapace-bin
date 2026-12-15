package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var workspace_statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show server-tracked checkout and working-copy dirty status for a workspace",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workspace_statusCmd).Standalone()

	workspace_statusCmd.Flags().BoolP("help", "h", false, "Print help")
	workspace_statusCmd.Flags().String("repo-dir", "", "Optional workspace directory (defaults to current directory)")
	workspace_statusCmd.Flags().String("workspace-name", "", "Workspace name to inspect (defaults to active workspace name)")
	workspaceCmd.AddCommand(workspace_statusCmd)

	carapace.Gen(workspace_statusCmd).FlagCompletion(carapace.ActionMap{
		"repo-dir": carapace.ActionDirectories(),
	})
}
