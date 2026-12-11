package snippet

import (
	"strings"

	"github.com/carapace-sh/carapace/pkg/state"
)

// stateSnippet returns the state directory setup fragment for the given
// shell with the given state file content spliced in, indented to fit
// the calling snippet template.
func stateSnippet(shell string, content string, indent string) string {
	fragment, err := state.Snippet(shell, content)
	if err != nil {
		panic(err) // only invoked with supported shells
	}
	return indent + strings.ReplaceAll(fragment, "\n", "\n"+indent)
}
