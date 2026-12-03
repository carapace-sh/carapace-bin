package cmd

import (
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bridge/pkg/actions/bridge"
	"github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	"github.com/spf13/cobra"
)

var interdiffCmd = &cobra.Command{
	Use:   "interdiff",
	Short: "Show differences between the diffs of two revsets",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(interdiffCmd).Standalone()

	interdiffCmd.Flags().Bool("color-words", false, "Show a word-level diff with changes indicated only by color")
	interdiffCmd.Flags().String("context", "", "Number of lines of context to show")
	interdiffCmd.Flags().StringSliceP("from", "f", nil, "The first revision(s) to compare (default: @)")
	interdiffCmd.Flags().Bool("git", false, "Show a Git-format diff")
	interdiffCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	interdiffCmd.Flags().BoolP("ignore-all-space", "w", false, "Ignore whitespace when comparing lines")
	interdiffCmd.Flags().BoolP("ignore-space-change", "b", false, "Ignore changes in amount of whitespace when comparing lines")
	interdiffCmd.Flags().Bool("name-only", false, "For each path, show only its path")
	interdiffCmd.Flags().Bool("stat", false, "Show a histogram of the changes")
	interdiffCmd.Flags().BoolP("summary", "s", false, "For each path, show only whether it was modified, added, or deleted")
	interdiffCmd.Flags().StringSliceP("to", "t", nil, "The second revision(s) to compare (default: @)")
	interdiffCmd.Flags().String("tool", "", "Generate diff by external command")
	interdiffCmd.Flags().Bool("types", false, "For each path, show only its type before and after")
	rootCmd.AddCommand(interdiffCmd)

	carapace.Gen(interdiffCmd).FlagCompletion(carapace.ActionMap{
		"from": jj.ActionRevsets(jj.RevOpts{}.Default()),
		"to":   jj.ActionRevsets(jj.RevOpts{}.Default()),
		"tool": bridge.ActionCarapaceBin().Split(),
	})

	carapace.Gen(interdiffCmd).PositionalAnyCompletion(
		carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			fromFlag := interdiffCmd.Flag("from")
			toFlag := interdiffCmd.Flag("to")
			if !fromFlag.Changed && !toFlag.Changed {
				return carapace.ActionValues()
			}

			from, to := "@", "@"
			if f := interdiffCmd.Flag("from"); f.Changed {
				vals, err := interdiffCmd.Flags().GetStringSlice("from")
				if err != nil {
					return carapace.ActionMessage(err.Error())
				}
				from = strings.Join(vals, " | ")
			}
			if f := interdiffCmd.Flag("to"); f.Changed {
				vals, err := interdiffCmd.Flags().GetStringSlice("to")
				if err != nil {
					return carapace.ActionMessage(err.Error())
				}
				to = strings.Join(vals, " | ")
			}
			return carapace.Batch(
				jj.ActionRevDiffs(from),
				jj.ActionRevDiffs(to),
			).ToA().FilterArgs()
		}),
	)
}
