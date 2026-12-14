package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var workspace_listCmd = &cobra.Command{
	Use:   "list",
	Short: "List server-tracked workspaces registered in this repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workspace_listCmd).Standalone()

	workspace_listCmd.Flags().BoolP("help", "h", false, "Print help")
	workspace_listCmd.Flags().String("repo-dir", "", "Optional workspace directory (defaults to current directory)")
	workspaceCmd.AddCommand(workspace_listCmd)

	carapace.Gen(workspace_listCmd).FlagCompletion(carapace.ActionMap{
		"repo-dir": carapace.ActionDirectories(),
	})
}
