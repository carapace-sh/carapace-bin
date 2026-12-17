package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pull_deleteCmd = &cobra.Command{
	Use:     "delete",
	Short:   "Delete a pull request",
	Aliases: []string{"rm"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_deleteCmd).Standalone()

	pull_deleteCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pull_deleteCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pull_deleteCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(pull_deleteCmd).PositionalCompletion(
		tangled.ActionPulls(tangled.TicketOpts{}.Default()),
	)

	carapace.Gen(pull_deleteCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	pullCmd.AddCommand(pull_deleteCmd)
}
