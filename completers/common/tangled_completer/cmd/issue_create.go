package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var issue_createCmd = &cobra.Command{
	Use:     "create",
	Short:   "Create an issue",
	Aliases: []string{"new"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(issue_createCmd).Standalone()

	issue_createCmd.Flags().StringSlice("assign", nil, "Assign an account. The argument can be one of: a handle, a DID, or `me`")
	issue_createCmd.Flags().StringSliceP("attach", "a", nil, "Attach an image or MP4 video (can be repeated)")
	issue_createCmd.Flags().StringP("body", "b", "", "Body in Markdown. Pass - to read from stdin")
	issue_createCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	issue_createCmd.Flags().StringSlice("label", nil, "Add a label")
	issue_createCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	issue_createCmd.Flags().StringP("title", "t", "", "Title of the issue [default: written in your editor]")
	issue_createCmd.Flags().BoolP("version", "V", false, "Print version")
	issue_createCmd.MarkFlagRequired("title")

	carapace.Gen(issue_createCmd).FlagCompletion(carapace.ActionMap{
		"assign": tangled.ActionAccounts(),
		"attach": carapace.ActionFiles(),
		"label":  tangled.ActionLabels(),
	})

	carapace.Gen(issue_createCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	issueCmd.AddCommand(issue_createCmd)
}
