package cmd

import (
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/completers/common/git_completer/cmd/common"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	"github.com/carapace-sh/carapace/pkg/style"
	"github.com/spf13/cobra"
)

var diffIndexCmd = &cobra.Command{
	Use:     "diff-index",
	Short:   "Compare a tree to the working tree or index",
	Run:     func(cmd *cobra.Command, args []string) {},
	GroupID: groups[group_low_level_interrogator].ID,
}

func init() {
	carapace.Gen(diffIndexCmd).Standalone()

	diffIndexCmd.Flags().StringS("G", "G", "", "look for differences whose patch text contains added/removed lines that match <regex>")
	diffIndexCmd.Flags().BoolS("m", "m", false, "make git diff-index say that all non-checked-out files are up to date")
	diffIndexCmd.Flags().Bool("merge-base", false, "use the merge base between <tree-ish> and HEAD")
	common.AddDiffFlags(diffIndexCmd)
	rootCmd.AddCommand(diffIndexCmd)

	carapace.Gen(diffIndexCmd).PositionalCompletion(
		git.ActionRefs(git.RefOption{}.Default()),
	)

	carapace.Gen(diffIndexCmd).PositionalAnyCompletion(actionDiffIndexPaths(diffIndexCmd))
	carapace.Gen(diffIndexCmd).DashAnyCompletion(carapace.ActionPositional(diffIndexCmd))
}

func actionDiffIndexPaths(cmd *cobra.Command) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		args := []string{"diff-index", "--relative", "--name-only", "-z"}
		for _, flag := range []string{"cached", "merge-base"} {
			if cmd.Flag(flag).Changed {
				args = append(args, "--"+flag)
			}
		}
		if cmd.Flag("m").Changed {
			args = append(args, "-m")
		}
		args = append(args, "--end-of-options", c.Args[0], "--")
		return carapace.ActionExecCommand("git", args...)(func(output []byte) carapace.Action {
			paths := strings.Split(string(output), "\x00")
			paths = paths[:len(paths)-1] // Git terminates each path with NUL.
			if strings.HasPrefix(c.Value, "./") {
				for i := range paths {
					paths[i] = "./" + paths[i]
				}
			}
			return carapace.ActionValues(paths...).Filter(c.Args[1:]...).StyleF(style.ForPathExt).Tag("changed files")
		})
	})
}
