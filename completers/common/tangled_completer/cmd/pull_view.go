package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pull_viewCmd = &cobra.Command{
	Use:     "view",
	Short:   "Show a pull request",
	Aliases: []string{"show"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_viewCmd).Standalone()

	pull_viewCmd.Flags().BoolP("comments", "c", false, "Include the comments")
	pull_viewCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pull_viewCmd.Flags().Bool("no-patch", false, "Don't show the diff")
	pull_viewCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pull_viewCmd.Flags().BoolP("version", "V", false, "Print version")
	pull_viewCmd.Flags().Bool("web", false, "Open it in the browser instead of printing it")

	carapace.Gen(pull_viewCmd).PositionalCompletion(
		tangled.ActionPulls(tangled.TicketOpts{}.Default()),
	)

	carapace.Gen(pull_viewCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionTicketTemplates(),
	})
	pullCmd.AddCommand(pull_viewCmd)
}
