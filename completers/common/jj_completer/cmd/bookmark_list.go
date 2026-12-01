package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	"github.com/spf13/cobra"
)

var bookmark_listCmd = &cobra.Command{
	Use:     "list [OPTIONS] [NAMES]...",
	Short:   "List bookmarks and their targets",
	Aliases: []string{"l"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(bookmark_listCmd).Standalone()

	bookmark_listCmd.Flags().Bool("all", false, "Show all tracked and untracked remote bookmarks including the ones whose targets are synchronized with the local bookmarks")
	bookmark_listCmd.Flags().BoolP("all-remotes", "a", false, "Show all tracked and untracked remote bookmarks including the ones whose targets are synchronized with the local bookmarks")
	bookmark_listCmd.Flags().BoolP("conflicted", "c", false, "Show conflicted bookmarks only")
	bookmark_listCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	bookmark_listCmd.Flags().StringSlice("remote", nil, "Show all tracked and untracked remote bookmarks belonging to this remote")
	bookmark_listCmd.Flags().StringSliceP("revision", "r", nil, "Show bookmarks whose local targets are in the given revisions")
	bookmark_listCmd.Flags().StringSlice("revisions", nil, "Show bookmarks whose local targets are in the given revisions")
	bookmark_listCmd.Flags().StringSlice("sort", nil, "Sort bookmarks based on the given key (or multiple keys)")
	bookmark_listCmd.Flags().StringP("template", "T", "", "Render each bookmark using the given template")
	bookmark_listCmd.Flags().BoolP("tracked", "t", false, "Show tracked remote bookmarks only")
	bookmark_listCmd.Flag("all").Hidden = true
	bookmark_listCmd.Flag("revisions").Hidden = true
	bookmarkCmd.AddCommand(bookmark_listCmd)

	bookmark_listCmd.MarkFlagsMutuallyExclusive("all-remotes", "conflicted")

	carapace.Gen(bookmark_listCmd).FlagCompletion(carapace.ActionMap{
		"remote":    jj.ActionRemotes(),
		"revision":  jj.ActionRevsets(jj.RevOpts{}.Default()).UniqueList(","),
		"revisions": jj.ActionRevsets(jj.RevOpts{}.Default()).UniqueList(","),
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
		).UniqueList(","),
		"template": jj.ActionCommitRefTemplates(),
	})

	carapace.Gen(bookmark_listCmd).PositionalAnyCompletion(
		jj.ActionLocalBookmarks().FilterArgs(),
	)
}
