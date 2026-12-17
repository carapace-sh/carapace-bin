package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pull_assignCmd = &cobra.Command{
	Use:   "assign",
	Short: "Assign accounts to a pull request, or unassign them",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_assignCmd).Standalone()

	pull_assignCmd.Flags().Bool("clear", false, "Unassign everyone before assigning the accounts given")
	pull_assignCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pull_assignCmd.Flags().StringSliceP("remove", "r", nil, "Unassign an account (can be repeated)")
	pull_assignCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pull_assignCmd.Flags().BoolP("version", "V", false, "Print version")
	carapace.Gen(pull_assignCmd).PositionalCompletion(
		tangled.ActionPulls(tangled.TicketOpts{}.Default()),
	)

	carapace.Gen(pull_assignCmd).PositionalAnyCompletion(
		carapace.Batch(tangled.ActionAccounts(), carapace.ActionValues("me")).ToA(),
	)

	carapace.Gen(pull_assignCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	pullCmd.AddCommand(pull_assignCmd)
}
