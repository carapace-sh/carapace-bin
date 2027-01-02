package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var coverageCmd = &cobra.Command{
	Use:   "coverage <root>",
	Short: "Estimate startup instruction coverage for one working directory",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(coverageCmd).Standalone()

	coverageCmd.Flags().String("cwd", ".", "launch directory relative to root")
	coverageCmd.Flags().StringArray("fallback", nil, "codex fallback text filename, repeat in priority order")
	coverageCmd.Flags().String("format", "text", "set the output format")
	coverageCmd.Flags().String("harness", "", "select the agent harness")
	coverageCmd.Flags().String("max-bytes", "", "codex project_doc_max_bytes")
	coverageCmd.Flags().StringArray("require", nil, "require a marker line in a root-relative guide")
	coverageCmd.Flags().String("warn-bytes", "", "advise if selected source bytes exceed this budget")
	coverageCmd.MarkFlagRequired("harness")
	coverageCmd.Flag("require").Nargs = 2
	rootCmd.AddCommand(coverageCmd)

	carapace.Gen(coverageCmd).FlagCompletion(carapace.ActionMap{
		"cwd":     carapace.ActionDirectories(),
		"format":  carapace.ActionValues("json", "text"),
		"harness": carapace.ActionValues("claude-code", "codex"),
		"require": carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			if len(c.Parts) == 0 {
				return carapace.ActionFiles()
			}
			return carapace.ActionValues()
		}),
	})

	carapace.Gen(coverageCmd).PositionalCompletion(carapace.ActionDirectories())
}
