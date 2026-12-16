package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var repo_forkCmd = &cobra.Command{
	Use:   "fork",
	Short: "Fork the repository to your account",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_forkCmd).Standalone()

	repo_forkCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	repo_forkCmd.Flags().String("knot", "", "Knot to host the fork [config: repo.default-knot]")
	repo_forkCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	repo_forkCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(repo_forkCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	repoCmd.AddCommand(repo_forkCmd)
}
