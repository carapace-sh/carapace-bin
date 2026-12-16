package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var comment_createCmd = &cobra.Command{
	Use:     "create",
	Short:   "Comment on an issue or pull request",
	Aliases: []string{"new"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(comment_createCmd).Standalone()

	comment_createCmd.Flags().StringSliceP("attach", "a", nil, "Attach an image or MP4 video (can be repeated); put ![alt](FILE) in the body to place it, otherwise it goes at the end")
	comment_createCmd.Flags().StringP("body", "b", "", "Body in Markdown, or - to read it from stdin")
	comment_createCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	comment_createCmd.Flags().StringP("revision", "r", "", "Pin the comment to a commit of the pull request: a full hash or a revision in this checkout")
	comment_createCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	comment_createCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(comment_createCmd).FlagCompletion(carapace.ActionMap{
		"attach":   carapace.ActionFiles(),
		"revision": git.ActionRefs(git.RefOption{LocalBranches: true, RemoteBranches: true, Heads: true, Tags: true}),
	})

	carapace.Gen(comment_createCmd).PositionalCompletion(
		tangled.ActionTickets(tangled.TicketOpts{}.Default()),
	)

	carapace.Gen(comment_createCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	commentCmd.AddCommand(comment_createCmd)
}
