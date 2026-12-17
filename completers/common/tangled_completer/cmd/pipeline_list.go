package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pipeline_listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List pipelines, newest first",
	Aliases: []string{"ls"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_listCmd).Standalone()

	pipeline_listCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pipeline_listCmd.Flags().StringP("limit", "L", "30", "Limit the number of pipelines, up to 1000")
	pipeline_listCmd.Flags().StringSliceP("revision", "r", nil, "Filter on pipelines for these commit-ish: a hash, branch or HEAD, that can be resolved in this checkout (can be repeated)")
	pipeline_listCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pipeline_listCmd.Flags().StringSliceP("trigger", "t", nil, "Filter on pipelines started by these event kinds (can be repeated or comma-separated)")
	pipeline_listCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(pipeline_listCmd).FlagCompletion(carapace.ActionMap{
		"revision": git.ActionRefs(git.RefOption{LocalBranches: true, RemoteBranches: true, Heads: true, Tags: true}),
		"trigger":  carapace.ActionValues("manual", "pr", "pull", "pull-request", "push", "schedule"),
	})

	carapace.Gen(pipeline_listCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionPipelineTemplates(),
	})
	pipelineCmd.AddCommand(pipeline_listCmd)
}
