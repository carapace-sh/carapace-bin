package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var repo_deleteCmd = &cobra.Command{
	Use:     "delete",
	Short:   "Delete the repository",
	Aliases: []string{"rm"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_deleteCmd).Standalone()

	repo_deleteCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	repo_deleteCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	repo_deleteCmd.Flags().BoolP("version", "V", false, "Print version")
	repo_deleteCmd.Flags().Bool("yes", false, "Don't ask to confirm the name of the repository")

	carapace.Gen(repo_deleteCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	repoCmd.AddCommand(repo_deleteCmd)
}
