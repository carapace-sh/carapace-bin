package cmd

import (
	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/spf13/cobra"
)

var repo_editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Edit the description, website, spindle or topics of the repository",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(repo_editCmd).Standalone()

	repo_editCmd.Flags().StringSlice("add-topic", nil, "Add a topic (can be repeated)")
	repo_editCmd.Flags().StringP("description", "d", "", "New description, or - to read it from stdin")
	repo_editCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	repo_editCmd.Flags().Bool("no-description", false, "Remove the description")
	repo_editCmd.Flags().Bool("no-spindle", false, "Remove the spindle")
	repo_editCmd.Flags().Bool("no-topics", false, "Remove all topics")
	repo_editCmd.Flags().Bool("no-website", false, "Remove the website")
	repo_editCmd.Flags().StringSlice("remove-topic", nil, "Remove a topic (can be repeated)")
	repo_editCmd.Flags().String("spindle", "", "New spindle: a did:web or a URL")
	repo_editCmd.Flags().StringP("template", "T", "", "Output template: default, json, markdown, a named template from [templates], or a template expression; see `tangled config templates` [config: ui.template]")
	repo_editCmd.Flags().StringSlice("topic", nil, "Replace the topics (can be repeated)")
	repo_editCmd.Flags().BoolP("version", "V", false, "Print version")
	repo_editCmd.Flags().String("website", "", "New website URL")

	carapace.Gen(repo_editCmd).FlagCompletion(carapace.ActionMap{
		"template": tangled.ActionWriteTemplates(),
	})
	repoCmd.AddCommand(repo_editCmd)
}
