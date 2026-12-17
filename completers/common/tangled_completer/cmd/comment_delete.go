package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var comment_deleteCmd = &cobra.Command{
	Use:     "delete",
	Short:   "Delete a comment",
	Aliases: []string{"rm"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(comment_deleteCmd).Standalone()

	comment_deleteCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	comment_deleteCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	comment_deleteCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(comment_deleteCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	commentCmd.AddCommand(comment_deleteCmd)
}
