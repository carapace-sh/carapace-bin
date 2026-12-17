package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var pull_createCmd = &cobra.Command{
	Use:     "create",
	Short:   "Create a pull request from a branch",
	Aliases: []string{"new"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(pull_createCmd).Standalone()

	pull_createCmd.Flags().StringSlice("assign", nil, "Assign an account. The argument can be one of: a handle, a DID, or `me`")
	pull_createCmd.Flags().StringSliceP("attach", "a", nil, "Attach an image or MP4 video (can be repeated)")
	pull_createCmd.Flags().StringP("body", "b", "", "Body in Markdown. Pass - to read from stdin")
	pull_createCmd.Flags().Bool("fill", false, "Adopt the title and body from the last commit")
	pull_createCmd.Flags().String("from", "", "Source branch")
	pull_createCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	pull_createCmd.Flags().StringSlice("label", nil, "Add a label")
	pull_createCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	pull_createCmd.Flags().StringP("title", "t", "", "Title of the pull request")
	pull_createCmd.Flags().String("to", "", "Branch to merge into")
	pull_createCmd.Flags().BoolP("version", "V", false, "Print version")

	carapace.Gen(pull_createCmd).FlagCompletion(carapace.ActionMap{
		"assign": tangled.ActionAccounts(),
		"attach": carapace.ActionFiles(),
		"from":   git.ActionRefs(git.RefOption{LocalBranches: true, RemoteBranches: true}),
		"label":  tangled.ActionLabels(),
		"to":     git.ActionRefs(git.RefOption{LocalBranches: true, RemoteBranches: true}),
	})

	carapace.Gen(pull_createCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	pullCmd.AddCommand(pull_createCmd)
}
