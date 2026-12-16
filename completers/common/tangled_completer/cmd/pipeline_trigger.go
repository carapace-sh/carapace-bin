package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pipeline_triggerCmd = &cobra.Command{
	Use:   "trigger",
	Short: "Start the manual workflows on a commit",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pipeline_triggerCmd).Standalone()

	pipeline_triggerCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pipeline_triggerCmd.Flags().StringSliceP("input", "i", nil, "Input for the workflows, given to them as TANGLED_INPUT_<KEY> (can be repeated)")
	pipeline_triggerCmd.Flags().String("ref", "", "Ref the commit came from, such as main or refs/tags/v1")
	pipeline_triggerCmd.Flags().StringP("revision", "r", "HEAD", "Commit to run on: a hash, branch, tag or HEAD")
	pipeline_triggerCmd.Flags().BoolP("version", "V", false, "Print version")
	pipeline_triggerCmd.Flags().StringSliceP("workflow", "w", nil, "Only this workflow, such as deploy.yml (can be repeated)")

	carapace.Gen(pipeline_triggerCmd).FlagCompletion(carapace.ActionMap{
		"ref":      git.ActionRefs(git.RefOption{LocalBranches: true, RemoteBranches: true, Heads: true, Tags: true}),
		"revision": git.ActionRefs(git.RefOption{LocalBranches: true, RemoteBranches: true, Heads: true, Tags: true}),
		"workflow": tangled.ActionWorkflows(),
	})

	pipelineCmd.AddCommand(pipeline_triggerCmd)
}
