package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var workspace_help_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Remove a server-tracked workspace metadata entry from `WorkspaceService` (does not remove the workspace from repository history; run `jj workspace forget <name>` to forget it from views)",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workspace_help_deleteCmd).Standalone()

	workspace_helpCmd.AddCommand(workspace_help_deleteCmd)
}
