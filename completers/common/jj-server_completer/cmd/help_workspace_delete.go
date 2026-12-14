package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_workspace_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Remove a server-tracked workspace metadata entry from `WorkspaceService` (does not remove the workspace from repository history; run `jj workspace forget <name>` to forget it from views)",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_workspace_deleteCmd).Standalone()

	help_workspaceCmd.AddCommand(help_workspace_deleteCmd)
}
