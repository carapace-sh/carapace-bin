package git

import (
	"strings"

	"github.com/carapace-sh/carapace"
)

// ActionWorktrees completes worktrees
//
//	/tmp/carapace-spec.git ((bare))
//	/tmp/carapace-spec.git/mexample (a3d9c48 [doc-usage])
func ActionWorktrees() carapace.Action {
	// porcelain keeps each path on its own line, so paths with spaces stay whole
	return carapace.ActionExecCommand("git", "worktree", "list", "--porcelain")(func(output []byte) carapace.Action {
		vals := make([]string, 0)
		for entry := range strings.SplitSeq(string(output), "\n\n") {
			var path string
			var description []string
			for line := range strings.SplitSeq(entry, "\n") {
				switch key, value, _ := strings.Cut(line, " "); key {
				case "worktree":
					path = value
				case "HEAD":
					description = append(description, value[:min(7, len(value))])
				case "branch":
					description = append(description, "["+strings.TrimPrefix(value, "refs/heads/")+"]")
				case "detached":
					description = append(description, "(detached HEAD)")
				case "bare":
					description = append(description, "(bare)")
				case "locked", "prunable":
					description = append(description, key)
				}
			}
			if path != "" {
				vals = append(vals, path, strings.Join(description, " "))
			}
		}
		return carapace.ActionValuesDescribed(vals...)
	}).Tag("worktrees").UidF(Uid("worktree"))
}
