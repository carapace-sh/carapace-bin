package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var issue_deleteCmd = &cobra.Command{
	Use:     "delete",
	Short:   "Delete an issue",
	Aliases: []string{"rm"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_deleteCmd).Standalone()

	issue_deleteCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	issue_deleteCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	issue_deleteCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(issue_deleteCmd).PositionalCompletion(
		tangled.ActionIssues(tangled.TicketOpts{}.Default()),
	)

	carapace.Gen(issue_deleteCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	issueCmd.AddCommand(issue_deleteCmd)
}
