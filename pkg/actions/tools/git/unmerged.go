package git

import (
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/style"
)

// ActionUnmergedFiles completes unmerged files
//
//	file1.txt
//	dirA/file2.txt
func ActionUnmergedFiles() carapace.Action {
	return carapace.ActionExecCommand("git", "ls-files", "--unmerged", "-z")(func(output []byte) carapace.Action {
		lines := strings.Split(string(output), "\x00")

		vals := make([]string, 0)
		for _, line := range lines {
			if _, path, ok := strings.Cut(line, "\t"); ok { // <mode> <object> <stage>\t<path>
				vals = append(vals, path)
			}
		}
		return carapace.ActionValues(vals...).StyleF(style.ForPath)
	})
}
