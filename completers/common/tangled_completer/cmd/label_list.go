package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var label_listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List the labels of the repository",
	Aliases: []string{"ls"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(label_listCmd).Standalone()

	label_listCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	label_listCmd.Flags().StringP("limit", "L", "30", "Limit the number of results, up to 1000")
	label_listCmd.Flags().String("order", "newest", "Show the newest or oldest first")
	label_listCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	label_listCmd.Flags().BoolP("version", "V", false, "Print version")
	carapace.Gen(label_listCmd).FlagCompletion(carapace.ActionMap{
		"order": carapace.ActionValues("newest", "oldest"),
	})
	carapace.Gen(label_listCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionTemplates(),
	})
	labelCmd.AddCommand(label_listCmd)
}
