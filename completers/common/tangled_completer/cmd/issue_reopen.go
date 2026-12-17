package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var issue_reopenCmd = &cobra.Command{
	Use:   "reopen",
	Short: "Reopen a closed issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_reopenCmd).Standalone()

	issue_reopenCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	issue_reopenCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	issue_reopenCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(issue_reopenCmd).PositionalCompletion(
		tangled.ActionIssues(tangled.TicketOpts{Closed: true}),
	)

	carapace.Gen(issue_reopenCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	issueCmd.AddCommand(issue_reopenCmd)
}
