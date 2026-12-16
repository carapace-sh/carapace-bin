package tangled

import (
	"strings"

	"github.com/carapace-sh/carapace"
)

// ActionRepositories completes repositories of tangled remotes in this checkout
//
//	tangled.org/core (origin)
func ActionRepositories() carapace.Action {
	return carapace.ActionExecCommand("git", "remote", "-v")(func(output []byte) carapace.Action {
		seen := map[string]bool{}
		vals := make([]string, 0)
		for _, line := range strings.Split(string(output), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			remote, url := fields[0], fields[1]
			var name string
			switch {
			case strings.HasPrefix(url, "https://tangled.org/"):
				name = strings.TrimSuffix(strings.TrimPrefix(url, "https://tangled.org/"), ".git")
			case strings.HasPrefix(url, "git@tangled.org:"):
				name = strings.TrimSuffix(strings.TrimPrefix(url, "git@tangled.org:"), ".git")
			default:
				continue
			}
			if name != "" && !seen[name] {
				seen[name] = true
				vals = append(vals, name, remote)
			}
		}
		return carapace.ActionValuesDescribed(vals...)
	}).Tag("repositories").UidF(Uid("repository")).QueryF(Uid("repository"))
}
