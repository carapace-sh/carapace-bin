package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var label_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Modify a label",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(label_editCmd).Standalone()

	label_editCmd.Flags().String("background", "", "New background color as a hex value, such as a855f7")
	label_editCmd.Flags().String("bg", "", "New background color as a hex value, such as a855f7")
	label_editCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	label_editCmd.Flags().StringP("name", "n", "", "New name")
	label_editCmd.Flags().Bool("no-background", false, "Remove the background color")
	label_editCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	label_editCmd.Flags().BoolP("version", "V", false, "Print version")
	carapace.Gen(label_editCmd).PositionalCompletion(
		tangled.ActionLabels(),
	)

	carapace.Gen(label_editCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionTemplates(),
	})
	labelCmd.AddCommand(label_editCmd)
}
