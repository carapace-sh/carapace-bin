package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bridge/pkg/actions/bridge"
	"github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	"github.com/spf13/cobra"
)

var squashCmd = &cobra.Command{
	Use:   "squash",
	Short: "Move changes from a revision into another revision",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(squashCmd).Standalone()

	squashCmd.Flags().StringSlice("after", nil, "(Experimental) The revision(s) to insert the new commit after (can be repeated to create a merge commit)")
	squashCmd.Flags().StringSlice("before", nil, "(Experimental) The revision(s) to insert the new commit before (can be repeated to create a merge commit)")
	squashCmd.Flags().StringSliceS("d", "d", nil, "(Experimental) The revision(s) to use as parent for the new commit (can be repeated to create a merge commit)")
	squashCmd.Flags().StringSlice("destination", nil, "(Experimental) The revision(s) to use as parent for the new commit (can be repeated to create a merge commit)")
	squashCmd.Flags().Bool("editor", false, "Open an editor to edit the description of the squashed revision")
	squashCmd.Flags().StringSliceP("from", "f", nil, "Revision(s) to squash from (default: @ if `-r` isn't given)")
	squashCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	squashCmd.Flags().StringSliceP("insert-after", "A", nil, "(Experimental) The revision(s) to insert the new commit after (can be repeated to create a merge commit)")
	squashCmd.Flags().StringSliceP("insert-before", "B", nil, "(Experimental) The revision(s) to insert the new commit before (can be repeated to create a merge commit)")
	squashCmd.Flags().BoolP("interactive", "i", false, "Interactively choose which parts to squash")
	squashCmd.Flags().StringP("into", "t", "", "Revision to squash into (default: @ if `-r` isn't given)")
	squashCmd.Flags().BoolP("keep-emptied", "k", false, "Do not abandon source revisions that become empty")
	squashCmd.Flags().StringSliceP("message", "m", nil, "The description to use for the squashed revision (don't open editor)")
	squashCmd.Flags().StringSliceP("onto", "o", nil, "(Experimental) The revision(s) to use as parent for the new commit (can be repeated to create a merge commit)")
	squashCmd.Flags().StringP("revision", "r", "", "Revision to squash into its parent (default: @)")
	squashCmd.Flags().String("to", "", "Revision to squash into (default: @ if `-r` isn't given)")
	squashCmd.Flags().String("tool", "", "The diff editor to use (implies --interactive)")
	squashCmd.Flags().BoolP("use-destination-message", "u", false, "Use the description of the destination revision and discard the description(s) of the source revision(s)")
	rootCmd.AddCommand(squashCmd)

	carapace.Gen(squashCmd).FlagCompletion(carapace.ActionMap{
		"after":         jj.ActionRevsets(jj.RevOpts{}.Default()),
		"before":        jj.ActionRevsets(jj.RevOpts{}.Default()),
		"from":          jj.ActionRevsets(jj.RevOpts{}.Default()),
		"insert-after":  jj.ActionRevsets(jj.RevOpts{}.Default()),
		"insert-before": jj.ActionRevsets(jj.RevOpts{}.Default()),
		"into":          jj.ActionRevsets(jj.RevOpts{}.Default()),
		"onto":          jj.ActionRevsets(jj.RevOpts{}.Default()),
		"revision":      jj.ActionRevsets(jj.RevOpts{}.Default()),
		"to":            jj.ActionRevsets(jj.RevOpts{}.Default()),
		"tool":          bridge.ActionCarapaceBin().Split(),
	})

	carapace.Gen(squashCmd).PositionalAnyCompletion(
		carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			revision := squashCmd.Flag("revision").Value.String()
			if !squashCmd.Flag("revision").Changed {
				if fromValues, err := squashCmd.Flags().GetStringSlice("from"); err != nil {
					return carapace.ActionMessage(err.Error())
				} else if len(fromValues) > 0 {
					revision = fromValues[0]
				}
			}
			if revision == "" {
				revision = "@"
			}
			return jj.ActionRevDiffs(revision).FilterArgs()
		}),
	)
}
