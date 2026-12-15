package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_importGitCmd = &cobra.Command{
	Use:   "import-git",
	Short: "Import commits, trees, blobs, symlinks, and branches from a Git repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_importGitCmd).Standalone()

	helpCmd.AddCommand(help_importGitCmd)
}
