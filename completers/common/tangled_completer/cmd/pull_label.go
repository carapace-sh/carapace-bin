package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pull_labelCmd = &cobra.Command{
	Use:   "label",
	Short: "Add or remove the labels of a pull request",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_labelCmd).Standalone()

	pull_labelCmd.Flags().Bool("clear", false, "Remove every label before adding the ones given")
	pull_labelCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pull_labelCmd.Flags().StringSliceP("remove", "r", nil, "Remove a label (can be repeated)")
	pull_labelCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pull_labelCmd.Flags().BoolP("version", "V", false, "Print version")
	carapace.Gen(pull_labelCmd).PositionalCompletion(
		tangled.ActionPulls(tangled.TicketOpts{}.Default()),
	)

	carapace.Gen(pull_labelCmd).PositionalAnyCompletion(
		tangled.ActionLabels(),
	)

	carapace.Gen(pull_labelCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	pullCmd.AddCommand(pull_labelCmd)
}
