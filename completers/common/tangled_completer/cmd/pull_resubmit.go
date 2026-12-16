package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pull_resubmitCmd = &cobra.Command{
	Use:   "resubmit",
	Short: "Submit a new version of a pull request's commits",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_resubmitCmd).Standalone()

	pull_resubmitCmd.Flags().String("after", "", "Only submit if the latest version is this one, counting from 0")
	pull_resubmitCmd.Flags().String("base", "", "Commit that the change starts from: a full hash or a revision in this checkout [default: where the head meets the target branch]")
	pull_resubmitCmd.Flags().String("head", "", "Last commit of the change: a full hash or a revision in this checkout [default: the tip of the pull request's branch]")
	pull_resubmitCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pull_resubmitCmd.Flags().String("source-branch", "", "Branch that contains the head commit [default: the branch of the latest version]")
	pull_resubmitCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pull_resubmitCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(pull_resubmitCmd).FlagCompletion(carapace.ActionMap{
		"base":          git.ActionRefs(git.RefOption{LocalBranches: true, RemoteBranches: true, Heads: true, Tags: true}),
		"head":          git.ActionRefs(git.RefOption{LocalBranches: true, RemoteBranches: true, Heads: true, Tags: true}),
		"source-branch": git.ActionLocalBranches(),
	})

	carapace.Gen(pull_resubmitCmd).PositionalCompletion(
		tangled.ActionPulls(tangled.TicketOpts{}.Default()),
	)

	carapace.Gen(pull_resubmitCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	pullCmd.AddCommand(pull_resubmitCmd)
}
