package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var label_deleteCmd = &cobra.Command{
	Use:     "delete",
	Short:   "Delete a label",
	Aliases: []string{"rm"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(label_deleteCmd).Standalone()

	label_deleteCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	label_deleteCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	label_deleteCmd.Flags().BoolP("version", "V", false, "Print version")
	carapace.Gen(label_deleteCmd).PositionalCompletion(
		tangled.ActionLabels(),
	)

	carapace.Gen(label_deleteCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionTemplates(),
	})
	labelCmd.AddCommand(label_deleteCmd)
}
