package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var artifact_listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List artifacts, of the repository or of one tag",
	Aliases: []string{"ls"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(artifact_listCmd).Standalone()

	carapace.Gen(artifact_listCmd).FlagCompletion(carapace.ActionMap{
		"order": carapace.ActionValues("newest", "oldest"),
		"tag":   git.ActionTags(),
	})

	artifact_listCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	artifact_listCmd.Flags().StringP("limit", "L", "30", "Limit the number of results, up to 1000")
	artifact_listCmd.Flags().String("order", "newest", "Show the newest or oldest first")
	artifact_listCmd.Flags().String("tag", "", "Only artifacts of this tag")
	artifact_listCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	artifact_listCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(artifact_listCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionArtifactTemplates(),
	})
	artifactCmd.AddCommand(artifact_listCmd)
}
