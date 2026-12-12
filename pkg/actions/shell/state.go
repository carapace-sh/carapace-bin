package shell

import (
	"os"
	"strings"

	"github.com/carapace-sh/carapace/pkg/state"
)

const shellStateEnv = "CARAPACE_SHELL_STATE"
const maxStateLines = 100000

// readShellKey reads values from the state file of the given key within
// the state directory provided by the calling shell through
// CARAPACE_SHELL_STATE, falling back to the legacy CARAPACE_SHELL_<KEY>
// environment variable when unavailable.
func readShellKey(name string) []string {
	if content := state.Value(name); content != "" {
		return stateLines(content)
	}
	return strings.Fields(os.Getenv("CARAPACE_SHELL_" + strings.ToUpper(name)))
}

func stateLines(content string) []string {
	vals := make([]string, 0, 64)
	for _, line := range strings.Split(content, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			vals = append(vals, line)
			if len(vals) >= maxStateLines {
				break
			}
		}
	}
	return vals
}
