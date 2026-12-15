package cmd

import (
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/styles"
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

	carapace.Gen(initCmd).FlagCompletion(carapace.ActionMap{
		"index-commit":      actionIndexCommits(),
		"working-copy-type": carapace.ActionValuesDescribed("jj_server", "syncs state to WorkspaceService", "local", "plain local working copy implementation"),
	})
}

func actionIndexCommits() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionExecCommandE("jj", "--color", "never", "--ignore-working-copy", "log", "--no-graph", "--template", `commit_id ++ "\t" ++ description.first_line() ++ "\n"`)(func(output []byte, err error) carapace.Action {
			if err != nil {
				return carapace.ActionValues()
			}

			vals := make([]string, 0)
			for _, line := range strings.Split(string(output), "\n") {
				line = strings.TrimRight(line, "\r\n")
				if strings.TrimSpace(line) == "" {
					continue
				}
				id, desc, _ := strings.Cut(line, "\t")
				vals = append(vals, strings.TrimSpace(id), strings.TrimSpace(desc))
			}
			return carapace.ActionValuesDescribed(vals...).Tag("commits").Style(styles.Git.Commit)
		})
	})
}
