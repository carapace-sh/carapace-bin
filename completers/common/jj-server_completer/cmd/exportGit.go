package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var exportGitCmd = &cobra.Command{
	Use:   "export-git",
	Short: "Export commits, trees, blobs, symlinks, and bookmarks to a Git repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(exportGitCmd).Standalone()

	exportGitCmd.Flags().Bool("bare", false, "Initialize destination as a bare Git repository when creating a new directory")
	exportGitCmd.Flags().BoolP("force", "f", false, "Overwrite existing non-fast-forward Git branches in an existing destination repository")
	exportGitCmd.Flags().String("git-dir", "", "Destination Git repository directory (initialized automatically if absent)")
	exportGitCmd.Flags().BoolP("help", "h", false, "Print help")
	exportGitCmd.Flags().String("project-id", "", "Optional shared JJ Server project ID owning immutable objects (passing `--project-id` verifies project binding via `RegisterRepository`; omit when using read-only credentials)")
	exportGitCmd.Flags().String("repo-id", "", "Source JJ Server repository ID (defaults to current workspace's `repo_id`)")
	exportGitCmd.Flags().String("server", "", "Remote JJ Server gRPC URL (defaults to current workspace's `server_url`)")
	exportGitCmd.MarkFlagRequired("git-dir")
	rootCmd.AddCommand(exportGitCmd)

	carapace.Gen(exportGitCmd).FlagCompletion(carapace.ActionMap{
		"git-dir": carapace.ActionDirectories(),
	})
}
