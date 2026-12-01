package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	"github.com/spf13/cobra"
)

var file_annotateCmd = &cobra.Command{
	Use:   "annotate [OPTIONS] <PATHS>...",
	Short: "Show the source change for each line of the target file",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(file_annotateCmd).Standalone()

	file_annotateCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	file_annotateCmd.Flags().StringP("revision", "r", "", "an optional revision to start at")
	file_annotateCmd.Flags().StringP("template", "T", "", "Render each line using the given template")
	fileCmd.AddCommand(file_annotateCmd)

	carapace.Gen(file_annotateCmd).FlagCompletion(carapace.ActionMap{
		"revision": jj.ActionRevsets(jj.RevOpts{}.Default()).UniqueList(","),
		"template": jj.ActionAnnotationLineTemplates(),
	})

	carapace.Gen(file_annotateCmd).PositionalAnyCompletion(
		carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			revision := file_annotateCmd.Flag("revision").Value.String()
			if revision == "" {
				revision = "@"
			}
			return jj.ActionRevFiles(revision).FilterArgs()
		}),
	)
}
