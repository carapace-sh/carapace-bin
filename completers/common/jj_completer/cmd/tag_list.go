package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	"github.com/spf13/cobra"
)

var tag_listCmd = &cobra.Command{
	Use:     "list",
	Short:   "List tags and their targets",
	Aliases: []string{"l"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(tag_listCmd).Standalone()

	tag_listCmd.Flags().Bool("all", false, "Show all tracked and untracked remote tags including the ones whose targets are synchronized with the local tags")
	tag_listCmd.Flags().BoolP("all-remotes", "a", false, "Show all tracked and untracked remote tags including the ones whose targets are synchronized with the local tags")
	tag_listCmd.Flags().BoolP("conflicted", "c", false, "Show conflicted tags only")
	tag_listCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	tag_listCmd.Flags().StringSlice("remote", nil, "Show all tracked and untracked remote tags belonging to this remote")
	tag_listCmd.Flags().StringSliceP("revision", "r", nil, "Show tags whose local targets are in the given revisions")
	tag_listCmd.Flags().StringSlice("revisions", nil, "Show tags whose local targets are in the given revisions")
	tag_listCmd.Flags().StringSlice("sort", nil, "Sort tags based on the given key (or multiple keys)")
	tag_listCmd.Flags().StringP("template", "T", "", "Render each tag using the given template")
	tag_listCmd.Flags().BoolP("tracked", "t", false, "Show tracked remote tags only")
	tag_listCmd.Flag("all").Hidden = true
	tag_listCmd.Flag("revisions").Hidden = true
	tagCmd.AddCommand(tag_listCmd)

	carapace.Gen(tag_listCmd).FlagCompletion(carapace.ActionMap{
		"remote":    jj.ActionRemotes(),
		"revision":  jj.ActionRevsets(jj.RevOpts{}.Default()),
		"revisions": jj.ActionRevsets(jj.RevOpts{}.Default()),
		"sort": carapace.ActionValues(
			"author-date",
			"author-date-",
			"author-email",
			"author-email-",
			"author-name",
			"author-name-",
			"committer-date",
			"committer-date-",
			"committer-email",
			"committer-email-",
			"committer-name",
			"committer-name-",
			"name",
			"name-",
		).UniqueList(","), // TODO filter both asc/desc
		"template": jj.ActionCommitRefTemplates(),
	})

	carapace.Gen(tag_listCmd).PositionalAnyCompletion(
		jj.ActionTags(),
	)
}
