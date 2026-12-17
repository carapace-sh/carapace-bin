package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pull_reopenCmd = &cobra.Command{
	Use:   "reopen",
	Short: "Reopen a closed pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_reopenCmd).Standalone()

	pull_reopenCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pull_reopenCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pull_reopenCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(pull_reopenCmd).PositionalCompletion(
		tangled.ActionPulls(tangled.TicketOpts{Closed: true}),
	)

	carapace.Gen(pull_reopenCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	pullCmd.AddCommand(pull_reopenCmd)
}
