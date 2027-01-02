package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Add a pinned LintLang integration to the current repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(initCmd).Standalone()

	initCmd.Flags().Bool("advisory", false, "create a workflow for pull requests without a finding threshold")
	initCmd.Flags().StringArray("also-discover", nil, "also discover this literal filename with --independent-roots")
	initCmd.Flags().Bool("check", false, "compare without writing, exit 1 on a difference")
	initCmd.Flags().Bool("cross-file-preview", false, "compare files for opposite directives, repetitions and priority claims")
	initCmd.Flags().Bool("force", false, "replace an existing LintLang workflow")
	initCmd.Flags().Bool("github", false, "create a GitHub Actions workflow")
	initCmd.Flags().Bool("independent-roots", false, "check each non-overlapping --path directory separately")
	initCmd.Flags().StringArray("path", nil, "scan a repository-relative file or directory")
	initCmd.Flags().StringArray("require-directive", nil, "require this standalone wording with --cross-file-preview")
	initCmd.Flags().Bool("stdout", false, "print only the generated YAML")
	initCmd.MarkFlagRequired("github")
	initCmd.MarkFlagsMutuallyExclusive("stdout", "check", "force")
	rootCmd.AddCommand(initCmd)

	carapace.Gen(initCmd).FlagCompletion(carapace.ActionMap{
		"path": carapace.ActionFiles(),
	})
}
