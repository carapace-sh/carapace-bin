package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var artifact_uploadCmd = &cobra.Command{
	Use:   "upload",
	Short: "Upload files and attach them to a tag",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(artifact_uploadCmd).Standalone()

	artifact_uploadCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	artifact_uploadCmd.Flags().String("name", "", "Name of the artifact, if not the file name (only with a single file)")
	artifact_uploadCmd.Flags().String("tag", "", "Tag to attach the files to")
	artifact_uploadCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	artifact_uploadCmd.Flags().BoolP("version", "V", false, "Print version")
	artifact_uploadCmd.MarkFlagRequired("tag")

	carapace.Gen(artifact_uploadCmd).FlagCompletion(carapace.ActionMap{
		"tag": git.ActionTags(),
	})

	carapace.Gen(artifact_uploadCmd).PositionalAnyCompletion(
		carapace.ActionFiles(),
	)

	carapace.Gen(artifact_uploadCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	artifactCmd.AddCommand(artifact_uploadCmd)
}
