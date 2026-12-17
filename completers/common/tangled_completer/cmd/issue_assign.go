package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var issue_assignCmd = &cobra.Command{
	Use:   "assign",
	Short: "Assign accounts to an issue, or unassign them",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_assignCmd).Standalone()

	issue_assignCmd.Flags().Bool("clear", false, "Unassign everyone before assigning the accounts given")
	issue_assignCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	issue_assignCmd.Flags().StringSliceP("remove", "r", nil, "Unassign an account (can be repeated)")
	issue_assignCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	issue_assignCmd.Flags().BoolP("version", "V", false, "Print version")
	carapace.Gen(issue_assignCmd).PositionalCompletion(
		tangled.ActionIssues(tangled.TicketOpts{}.Default()),
	)

	carapace.Gen(issue_assignCmd).PositionalAnyCompletion(
		carapace.Batch(tangled.ActionAccounts(), carapace.ActionValues("me")).ToA(),
	)

	carapace.Gen(issue_assignCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	issueCmd.AddCommand(issue_assignCmd)
}
