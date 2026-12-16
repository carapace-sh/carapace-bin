package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var auth_statusCmd = &cobra.Command{
	Use:   "status",
	Short: "List the accounts you're logged in as, and refresh the session if needed",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(auth_statusCmd).Standalone()

	auth_statusCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	auth_statusCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	auth_statusCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(auth_statusCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionLoginTemplates(),
	})
	authCmd.AddCommand(auth_statusCmd)
}
