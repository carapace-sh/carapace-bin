package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var issue_labelCmd = &cobra.Command{
	Use:   "label",
	Short: "Add or remove the labels of an issue",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_labelCmd).Standalone()

	issue_labelCmd.Flags().Bool("clear", false, "Remove every label before adding the ones given")
	issue_labelCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	issue_labelCmd.Flags().StringSliceP("remove", "r", nil, "Remove a label (can be repeated)")
	issue_labelCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	issue_labelCmd.Flags().BoolP("version", "V", false, "Print version")
	carapace.Gen(issue_labelCmd).PositionalCompletion(
		tangled.ActionIssues(tangled.TicketOpts{}.Default()),
	)

	carapace.Gen(issue_labelCmd).PositionalAnyCompletion(
		tangled.ActionLabels(),
	)

	carapace.Gen(issue_labelCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	issueCmd.AddCommand(issue_labelCmd)
}
