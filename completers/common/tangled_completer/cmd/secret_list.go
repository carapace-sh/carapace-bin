package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var secret_listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List secret keys, never their values",
	Aliases: []string{"ls"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(secret_listCmd).Standalone()

	secret_listCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	secret_listCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	secret_listCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(secret_listCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionSecretTemplates(),
	})
	secretCmd.AddCommand(secret_listCmd)
}
