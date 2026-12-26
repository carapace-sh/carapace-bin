package snippet

import (
	"os"
	"slices"
	"strings"

	"github.com/carapace-sh/carapace-bin/pkg/env"
	"github.com/carapace-sh/carapace/pkg/state"
)

// stateSnippet returns the state directory setup fragment capturing the
// selected state items, indented to fit the calling snippet template. An empty
// string is returned when state capture is not selected or the runtime base is
// invalid, so the consumer can omit the state block entirely.
//
// CARAPACE_STATE controls capture through `state.SetupSelected`: unset selects
// nothing, "all" selects every supported item, and any other value is a
// comma-separated list of item names. When unset, the legacy CARAPACE_BUILTINS
// setting still enables the caller's default items.
func stateSnippet(shell string, indent string, items ...string) string {
	var fragment string
	var err error
	if os.Getenv(env.CARAPACE_STATE) == "" {
		if !stateEnabledByBuiltins(shell) {
			return ""
		}
		fragment, err = state.Setup(shell, items...) // legacy CARAPACE_BUILTINS gate: caller's default items
	} else {
		fragment, err = state.SetupSelected(shell)
	}
	if err != nil || fragment == "" {
		return ""
	}
	return indent + strings.ReplaceAll(strings.TrimSuffix(fragment, "\n"), "\n", "\n"+indent) + "\n"
}

func stateEnabledByBuiltins(shell string) bool {
	builtins := env.Builtins()
	if slices.Contains(builtins, shell) {
		return true
	}
	switch shell {
	case "bash-ble":
		// bash-ble captures when bash builtins are enabled.
		return slices.Contains(builtins, "bash")
	case "bash":
		// bash-ble embeds the bash completer and captures bash state too.
		return slices.Contains(builtins, "bash-ble")
	default:
		return false
	}
}
