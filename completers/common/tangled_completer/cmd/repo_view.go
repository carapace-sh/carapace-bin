package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var repo_viewCmd = &cobra.Command{
	Use:     "view",
	Short:   "Show the repository",
	Aliases: []string{"show"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_viewCmd).Standalone()

	repo_viewCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	repo_viewCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	repo_viewCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(repo_viewCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionRepoTemplates(),
	})
	repoCmd.AddCommand(repo_viewCmd)
}
