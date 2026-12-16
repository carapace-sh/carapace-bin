package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pull_createCmd = &cobra.Command{
	Use:     "create",
	Short:   "Create a pull request from a commit",
	Aliases: []string{"new"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_createCmd).Standalone()

	pull_createCmd.Flags().StringSliceP("attach", "a", nil, "Attach an image or MP4 video (can be repeated); put ![alt](FILE) in the body to place it, otherwise it goes at the end")
	pull_createCmd.Flags().StringP("body", "b", "", "Body in Markdown, or - to read it from stdin")
	pull_createCmd.Flags().String("head", "", "Commit to propose: a full hash or a revision in this checkout")
	pull_createCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pull_createCmd.Flags().StringSlice("label", nil, "Add a label (can be repeated)")
	pull_createCmd.Flags().String("source-branch", "", "Branch that contains the head commit")
	pull_createCmd.Flags().String("target", "", "Branch to merge into")
	pull_createCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pull_createCmd.Flags().StringP("title", "t", "", "Title of the pull request")
	pull_createCmd.Flags().BoolP("version", "V", false, "Print version")
	pull_createCmd.MarkFlagRequired("head")
	pull_createCmd.MarkFlagRequired("target")
	pull_createCmd.MarkFlagRequired("title")

	carapace.Gen(pull_createCmd).FlagCompletion(carapace.ActionMap{
		"attach":        carapace.ActionFiles(),
		"head":          git.ActionRefs(git.RefOption{LocalBranches: true, RemoteBranches: true, Heads: true, Tags: true}),
		"label":         tangled.ActionLabels(),
		"source-branch": git.ActionLocalBranches(),
		"target":        git.ActionRefs(git.RefOption{LocalBranches: true, RemoteBranches: true}),
	})

	carapace.Gen(pull_createCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	pullCmd.AddCommand(pull_createCmd)
}
