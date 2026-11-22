package snippet

import (
	"strings"

	"github.com/carapace-sh/carapace/pkg/state"
)

// stateSnippet returns the state directory setup fragment capturing the
// given standard state items, indented to fit the calling snippet
// template. An empty string is returned when the runtime base is
// invalid, so the consumer can omit the state block entirely.
func stateSnippet(shell string, indent string, items ...string) string {
	fragment, err := state.Setup(shell, items...)
	if err != nil {
		panic(err) // only invoked with supported shells and items
	}
	if fragment == "" {
		return ""
	}
	return indent + strings.ReplaceAll(strings.TrimSuffix(fragment, "\n"), "\n", "\n"+indent) + "\n"
}
