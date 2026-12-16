package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pull_mergeCmd = &cobra.Command{
	Use:   "merge",
	Short: "Merge a pull request into its target branch",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_mergeCmd).Standalone()

	pull_mergeCmd.Flags().String("author", "", "Author of the merge commit [default: the knot's committer]")
	pull_mergeCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pull_mergeCmd.Flags().Bool("manual", false, "Only mark the pull request as merged, when its commits are already on the target branch")
	pull_mergeCmd.Flags().StringP("message", "m", "", "Message for the merge commit, or - to read it from stdin [default: Merge pull request #ID, then the title]")
	pull_mergeCmd.Flags().StringP("style", "s", "rebase", "How to land the commits on the target branch")
	pull_mergeCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pull_mergeCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(pull_mergeCmd).FlagCompletion(carapace.ActionMap{
		"style": carapace.ActionValuesDescribed(
			"fast-forward-only", "",
			"merge", "Create a merge commit",
			"rebase", "Rebase the commits onto the target branch",
			"rebase-merge", "",
			"squash-rebase", "",
			"squash-rebase-merge", "",
		),
	})

	carapace.Gen(pull_mergeCmd).PositionalCompletion(
		tangled.ActionPulls(tangled.TicketOpts{Open: true}),
	)

	carapace.Gen(pull_mergeCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	pullCmd.AddCommand(pull_mergeCmd)
}
