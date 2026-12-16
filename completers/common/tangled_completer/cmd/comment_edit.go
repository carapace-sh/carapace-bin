package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var comment_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the body or pin of a comment",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(comment_editCmd).Standalone()

	comment_editCmd.Flags().StringSliceP("attach", "a", nil, "Attach an image or MP4 video (can be repeated); put ![alt](FILE) in the body to place it, otherwise it goes at the end")
	comment_editCmd.Flags().StringP("body", "b", "", "New body in Markdown, or - to read it from stdin")
	comment_editCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	comment_editCmd.Flags().StringP("revision", "r", "", "Pin the comment to a commit of the pull request, or move its pin")
	comment_editCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	comment_editCmd.Flags().Bool("unpin", false, "Remove the comment's pin")
	comment_editCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(comment_editCmd).FlagCompletion(carapace.ActionMap{
		"attach":   carapace.ActionFiles(),
		"revision": git.ActionRefs(git.RefOption{LocalBranches: true, RemoteBranches: true, Heads: true, Tags: true}),
	})

	carapace.Gen(comment_editCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	commentCmd.AddCommand(comment_editCmd)
}
