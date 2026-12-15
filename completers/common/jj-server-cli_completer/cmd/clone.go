package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	"github.com/spf13/cobra"
)

var cloneCmd = &cobra.Command{
	Use:   "clone",
	Short: "Clone an existing remote JJ Server repository and check out a revision",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(cloneCmd).Standalone()

	cloneCmd.Flags().BoolP("help", "h", false, "Print help")
	cloneCmd.Flags().String("project-id", "", "Optional shared project ID to verify against the remote repository (pass when cloning a multi-repo project to share local `jj-server-daemon` L1/L2 cache entries across repositories)")
	cloneCmd.Flags().StringP("revision", "r", "", "Revision (commit ID, change ID, or revset) to check out on clone")
	cloneCmd.Flags().String("server", "", "Remote gRPC server URL (e.g. http://127.0.0.1:8080)")
	cloneCmd.Flags().String("working-copy-type", "jj_server", "Working copy implementation (\"jj_server\" syncs state to WorkspaceService, or \"local\")")
	cloneCmd.Flags().String("workspace-name", "", "Optional workspace identifier (defaults to a unique ws-<short_id>)")
	cloneCmd.MarkFlagRequired("server")
	rootCmd.AddCommand(cloneCmd)

	carapace.Gen(cloneCmd).FlagCompletion(carapace.ActionMap{
		"revision":          jj.ActionRevsets(jj.RevOpts{}.Default()),
		"working-copy-type": carapace.ActionValuesDescribed("jj_server", "syncs state to WorkspaceService", "local", "plain local working copy implementation"),
	})
}
