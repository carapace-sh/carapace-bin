package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a remote JJ Server repository and local working copy",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(initCmd).Standalone()

	initCmd.Flags().Bool("create", false, "Create and register a new remote repository (default when --repo-id is omitted)")
	initCmd.Flags().BoolP("help", "h", false, "Print help")
	initCmd.Flags().StringSlice("index-commit", nil, "Full commit ID to index with its ancestors so it resolves when jj-server.sync-project-commits is false (repeatable)")
	initCmd.Flags().String("name", "", "Optional human-readable repository name when creating a new repository")
	initCmd.Flags().String("project-id", "", "Optional shared project ID owning commits, trees, symlinks, and blobs across repositories (pass when attaching with `--repo-id` to share local `jj-server-daemon` L1/L2 cache entries)")
	initCmd.Flags().String("repo-id", "", "Existing remote repository ID to attach to (or explicit ID when paired with --create)")
	initCmd.Flags().String("server", "", "Remote gRPC server URL (e.g. http://127.0.0.1:8080)")
	initCmd.Flags().String("working-copy-type", "jj_server", "Working copy implementation (\"jj_server\" syncs state to WorkspaceService, or \"local\")")
	initCmd.Flags().String("workspace-name", "default", "Local workspace identifier recorded in repository views")
	initCmd.MarkFlagRequired("server")
	rootCmd.AddCommand(initCmd)
}
