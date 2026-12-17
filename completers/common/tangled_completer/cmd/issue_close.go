package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var issue_closeCmd = &cobra.Command{
	Use:   "close",
	Short: "Close an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_closeCmd).Standalone()

	issue_closeCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	issue_closeCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	issue_closeCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(issue_closeCmd).PositionalCompletion(
		tangled.ActionIssues(tangled.TicketOpts{Open: true}),
	)

	carapace.Gen(issue_closeCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	issueCmd.AddCommand(issue_closeCmd)
}
