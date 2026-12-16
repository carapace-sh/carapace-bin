package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var comment_replyCmd = &cobra.Command{
	Use:   "reply",
	Short: "Reply to a comment on an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(comment_replyCmd).Standalone()

	comment_replyCmd.Flags().StringSliceP("attach", "a", nil, "Attach an image or MP4 video (can be repeated); put ![alt](FILE) in the body to place it, otherwise it goes at the end")
	comment_replyCmd.Flags().StringP("body", "b", "", "Body in Markdown, or - to read it from stdin")
	comment_replyCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	comment_replyCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	comment_replyCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(comment_replyCmd).FlagCompletion(carapace.ActionMap{
		"attach": carapace.ActionFiles(),
	})

	carapace.Gen(comment_replyCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	commentCmd.AddCommand(comment_replyCmd)
}
