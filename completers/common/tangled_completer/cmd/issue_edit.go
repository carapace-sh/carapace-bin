package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var issue_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the title or body of an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_editCmd).Standalone()

	issue_editCmd.Flags().StringSliceP("attach", "a", nil, "Attach an image or MP4 video (can be repeated); put ![alt](FILE) in the body to place it, otherwise it goes at the end")
	issue_editCmd.Flags().StringP("body", "b", "", "New body in Markdown, or - to read it from stdin")
	issue_editCmd.Flags().BoolP("help", "h", false, "Print help")
	issue_editCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	issue_editCmd.Flags().StringP("title", "t", "", "New title")
	issue_editCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(issue_editCmd).FlagCompletion(carapace.ActionMap{
		"attach": carapace.ActionFiles(),
	})

	carapace.Gen(issue_editCmd).PositionalCompletion(
		tangled.ActionIssues(tangled.TicketOpts{}.Default()),
	)

	carapace.Gen(issue_editCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	issueCmd.AddCommand(issue_editCmd)
}
