package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var repo_collaborator_listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List collaborators, newest first",
	Aliases: []string{"ls"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_collaborator_listCmd).Standalone()

	repo_collaborator_listCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	repo_collaborator_listCmd.Flags().StringP("limit", "L", "30", "Limit the number of results, up to 1000")
	repo_collaborator_listCmd.Flags().String("order", "newest", "Show the newest or oldest first")
	repo_collaborator_listCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	repo_collaborator_listCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(repo_collaborator_listCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionCollaboratorTemplates(),
	})
	repo_collaboratorCmd.AddCommand(repo_collaborator_listCmd)
}
