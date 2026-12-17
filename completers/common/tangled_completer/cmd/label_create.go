package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var label_createCmd = &cobra.Command{
	Use:     "create",
	Short:   "Create a label",
	Aliases: []string{"new"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(label_createCmd).Standalone()

	label_createCmd.Flags().String("background", "", "Background color as a hex value, such as a855f7")
	label_createCmd.Flags().String("bg", "", "Background color as a hex value, such as a855f7")
	label_createCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	label_createCmd.Flags().String("key", "", "Key that tickets store [default: made from the name, such as needs-review]")
	label_createCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	label_createCmd.Flags().BoolP("version", "V", false, "Print version")
	carapace.Gen(label_createCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionTemplates(),
	})
	labelCmd.AddCommand(label_createCmd)
}
