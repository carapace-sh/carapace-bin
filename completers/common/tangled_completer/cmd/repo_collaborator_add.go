package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var repo_collaborator_addCmd = &cobra.Command{
	Use:     "add",
	Short:   "Add a collaborator",
	Aliases: []string{"create", "new"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_collaborator_addCmd).Standalone()

	repo_collaborator_addCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	repo_collaborator_addCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	repo_collaborator_addCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(repo_collaborator_addCmd).PositionalCompletion(
		tangled.ActionAccounts(),
	)

	carapace.Gen(repo_collaborator_addCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	repo_collaboratorCmd.AddCommand(repo_collaborator_addCmd)
}
