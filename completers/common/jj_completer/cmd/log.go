package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bridge/pkg/actions/bridge"
	"github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	"github.com/spf13/cobra"
)

var logCmd = &cobra.Command{
	Use:   "log [OPTIONS] [PATHS]...",
	Short: "Show revision history",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(logCmd).Standalone()

	logCmd.Flags().Bool("color-words", false, "Show a word-level diff with changes indicated only by color")
	logCmd.Flags().String("context", "", "Number of lines of context to show")
	logCmd.Flags().Bool("count", false, "Print the number of commits instead of showing them")
	logCmd.Flags().Bool("git", false, "Show a Git-format diff")
	logCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	logCmd.Flags().Bool("ignore-all-space", false, "Ignore whitespace when comparing lines")
	logCmd.Flags().Bool("ignore-space-change", false, "Ignore changes in amount of whitespace when comparing lines")
	logCmd.Flags().StringP("limit", "n", "", "Limit number of revisions to show")
	logCmd.Flags().Bool("name-only", false, "For each path, show only its path")
	logCmd.Flags().BoolP("no-graph", "G", false, "Show a flat list of revisions instead of a graph")
	logCmd.Flags().BoolP("patch", "p", false, "Show patch")
	logCmd.Flags().Bool("reversed", false, "Show revisions in the opposite order (older revisions first)")
	logCmd.Flags().StringSliceP("revision", "r", nil, "Which revisions to show")
	logCmd.Flags().StringSlice("revisions", nil, "Which revisions to show")
	logCmd.Flags().Bool("stat", false, "Show a histogram of the changes")
	logCmd.Flags().BoolP("summary", "s", false, "For each path, show only whether it was modified, added, or deleted")
	logCmd.Flags().StringP("template", "T", "", "Render each revision using the given template")
	logCmd.Flags().String("tool", "", "Generate diff by external command")
	logCmd.Flags().Bool("types", false, "For each path, show only its type before and after")
	logCmd.Flag("revisions").Hidden = true
	rootCmd.AddCommand(logCmd)

	carapace.Gen(logCmd).FlagCompletion(carapace.ActionMap{
		"revision":  jj.ActionRevsets(jj.RevOpts{}.Default()),
		"revisions": jj.ActionRevsets(jj.RevOpts{}.Default()),
		"template":  jj.ActionCommitTemplates(),
		"tool":      bridge.ActionCarapaceBin().Split(),
	})

	carapace.Gen(logCmd).PositionalAnyCompletion(
		carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			revisions, err := logCmd.Flags().GetStringSlice("revision") // TODO use revsets.log if set and flag is not set
			if err != nil {
				return carapace.ActionMessage(err.Error())
			}
			if len(revisions) == 0 {
				return jj.ActionRevFiles("@")
			}
			if len(revisions) == 1 {
				return jj.ActionRevFiles(revisions[0])
			}
			batch := carapace.Batch()
			for _, revision := range revisions {
				batch = append(batch, jj.ActionRevFiles(revision))
			}
			return batch.ToA()
		}),
	)
}
