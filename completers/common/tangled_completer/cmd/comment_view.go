package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var comment_viewCmd = &cobra.Command{
	Use:     "view",
	Short:   "Show a comment",
	Aliases: []string{"show"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(comment_viewCmd).Standalone()

	comment_viewCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	comment_viewCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	comment_viewCmd.Flags().BoolP("version", "V", false, "Print version")
	comment_viewCmd.Flags().Bool("web", false, "Open it in the browser instead of printing it")

	carapace.Gen(comment_viewCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionCommentTemplates(),
	})
	commentCmd.AddCommand(comment_viewCmd)
}
