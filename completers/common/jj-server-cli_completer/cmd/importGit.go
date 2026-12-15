package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var importGitCmd = &cobra.Command{
	Use:   "import-git",
	Short: "Import commits, trees, blobs, symlinks, and branches from a Git repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(importGitCmd).Standalone()

	importGitCmd.Flags().Bool("create", false, "Register the target `--repo-id` if it does not exist yet")
	importGitCmd.Flags().String("git-dir", "", "Path to the local Git repository (working tree root or `.git` directory)")
	importGitCmd.Flags().BoolP("help", "h", false, "Print help")
	importGitCmd.Flags().String("project-id", "", "Optional shared project ID owning commits, trees, symlinks, and blobs")
	importGitCmd.Flags().String("repo-id", "", "Optional target repository ID (allocates a new repository when omitted)")
	importGitCmd.Flags().String("server", "", "Remote JJ Server gRPC URL (e.g. http://127.0.0.1:8080)")
	importGitCmd.MarkFlagRequired("git-dir")
	importGitCmd.MarkFlagRequired("server")
	rootCmd.AddCommand(importGitCmd)

	carapace.Gen(importGitCmd).FlagCompletion(carapace.ActionMap{
		"git-dir": carapace.ActionDirectories(),
	})
}
