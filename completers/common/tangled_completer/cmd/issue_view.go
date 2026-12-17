package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var issue_viewCmd = &cobra.Command{
	Use:     "view",
	Short:   "Show an issue",
	Aliases: []string{"show"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_viewCmd).Standalone()

	issue_viewCmd.Flags().BoolP("comments", "c", false, "Include the comments")
	issue_viewCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	issue_viewCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	issue_viewCmd.Flags().BoolP("version", "V", false, "Print version")
	issue_viewCmd.Flags().Bool("web", false, "Open it in the browser instead of printing it")

	carapace.Gen(issue_viewCmd).PositionalCompletion(
		tangled.ActionIssues(tangled.TicketOpts{}.Default()),
	)

	carapace.Gen(issue_viewCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionTicketTemplates(),
	})
	issueCmd.AddCommand(issue_viewCmd)
}
