package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pull_closeCmd = &cobra.Command{
	Use:   "close",
	Short: "Close a pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_closeCmd).Standalone()

	pull_closeCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pull_closeCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pull_closeCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(pull_closeCmd).PositionalCompletion(
		tangled.ActionPulls(tangled.TicketOpts{Open: true}),
	)

	carapace.Gen(pull_closeCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	pullCmd.AddCommand(pull_closeCmd)
}
