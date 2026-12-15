package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var repo_createCmd = &cobra.Command{
	Use:     "create",
	Short:   "Create a repository on a knot",
	Aliases: []string{"new"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_createCmd).Standalone()

	repo_createCmd.Flags().String("default-branch", "", "Default branch [default: chosen by the knot]")
	repo_createCmd.Flags().StringP("description", "d", "", "Description, or - to read it from stdin")
	repo_createCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	repo_createCmd.Flags().String("knot", "", "Knot to host the repository [config: repo.default-knot]")
	repo_createCmd.Flags().String("spindle", "", "Spindle: a did:web or a URL")
	repo_createCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	repo_createCmd.Flags().StringSlice("topic", nil, "Topic (can be repeated)")
	repo_createCmd.Flags().BoolP("version", "V", false, "Print version")
	repo_createCmd.Flags().String("visibility", "public", "Who can access the repository")
	repo_createCmd.Flags().String("website", "", "Website URL")

	carapace.Gen(repo_createCmd).FlagCompletion(carapace.ActionMap{
		"visibility": carapace.ActionValuesDescribed(
			"private", "The owner and the collaborators of the repository",
			"public", "Any account, and anyone without an account",
		),
	})

	carapace.Gen(repo_createCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	repoCmd.AddCommand(repo_createCmd)
}
