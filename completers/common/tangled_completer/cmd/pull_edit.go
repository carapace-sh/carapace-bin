package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pull_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the title or body of a pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_editCmd).Standalone()

	pull_editCmd.Flags().StringSliceP("attach", "a", nil, "Attach an image or MP4 video (can be repeated); put ![alt](FILE) in the body to place it, otherwise it goes at the end")
	pull_editCmd.Flags().StringP("body", "b", "", "New body in Markdown, or - to read it from stdin")
	pull_editCmd.Flags().BoolP("help", "h", false, "Print help")
	pull_editCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pull_editCmd.Flags().StringP("title", "t", "", "New title")
	pull_editCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(pull_editCmd).FlagCompletion(carapace.ActionMap{
		"attach": carapace.ActionFiles(),
	})

	carapace.Gen(pull_editCmd).PositionalCompletion(
		tangled.ActionPulls(tangled.TicketOpts{}.Default()),
	)

	carapace.Gen(pull_editCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	pullCmd.AddCommand(pull_editCmd)
}
