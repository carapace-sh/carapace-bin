package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	"github.com/carapace-sh/carapace/pkg/traverse"
	"github.com/spf13/cobra"
)

var workspace_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Remove a server-tracked workspace metadata entry from `WorkspaceService` (does not remove the workspace from repository history; run `jj workspace forget <name>` to forget it from views)",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workspace_deleteCmd).Standalone()

	workspace_deleteCmd.Flags().BoolP("help", "h", false, "Print help")
	workspace_deleteCmd.Flags().String("repo-dir", "", "Optional workspace directory (defaults to current directory)")
	workspaceCmd.AddCommand(workspace_deleteCmd)

	carapace.Gen(workspace_deleteCmd).FlagCompletion(carapace.ActionMap{
		"repo-dir": carapace.ActionDirectories(),
	})

	carapace.Gen(workspace_deleteCmd).PositionalCompletion(
		jj.ActionWorkspaces().ChdirF(traverse.Flag(workspace_deleteCmd.Flag("repo-dir"))),
	)
}
