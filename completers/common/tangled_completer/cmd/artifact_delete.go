package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var artifact_deleteCmd = &cobra.Command{
	Use:     "delete",
	Short:   "Delete an artifact",
	Aliases: []string{"rm"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(artifact_deleteCmd).Standalone()

	carapace.Gen(artifact_deleteCmd).FlagCompletion(carapace.ActionMap{
		"tag": git.ActionTags(),
	})

	artifact_deleteCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	artifact_deleteCmd.Flags().String("tag", "", "Look the artifact up by its name on this tag")
	artifact_deleteCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	artifact_deleteCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(artifact_deleteCmd).PositionalCompletion(
		tangled.ActionArtifacts(),
	)

	carapace.Gen(artifact_deleteCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	artifactCmd.AddCommand(artifact_deleteCmd)
}
