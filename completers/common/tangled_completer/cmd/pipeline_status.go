package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pipeline_statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the latest pipeline on a branch",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_statusCmd).Standalone()

	pipeline_statusCmd.Flags().StringP("branch", "b", "", "Branch to show [default: the branch of this checkout, or else the default branch]")
	pipeline_statusCmd.Flags().Bool("exit-status", false, "Exit with status 1 if the pipeline didn't succeed")
	pipeline_statusCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pipeline_statusCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pipeline_statusCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(pipeline_statusCmd).FlagCompletion(carapace.ActionMap{
		"branch": git.ActionRefs(git.RefOption{LocalBranches: true, RemoteBranches: true, Heads: true}),
	})

	carapace.Gen(pipeline_statusCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionPipelineTemplates(),
	})
	pipelineCmd.AddCommand(pipeline_statusCmd)
}
