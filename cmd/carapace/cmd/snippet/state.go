package snippet

import (
	"os"
	"slices"
	"strings"

	"github.com/carapace-sh/carapace-bin/pkg/env"
	"github.com/carapace-sh/carapace/pkg/state"
)

const (
	stateDisable  = "0"
	stateEnable   = "1"
	stateBuiltins = "builtins"
)

// stateSnippet returns the state directory setup fragment capturing the
// selected state items, indented to fit the calling snippet template. An empty
// string is returned when state capture is disabled or the runtime base is
// invalid, so the consumer can omit the state block entirely.
//
// CARAPACE_STATE controls capture: "0" disables it, "1" enables the
// shell-specific default, and any other value is forwarded to
// `state.SetupSelected` as a comma-separated list of item names or "all".
// When unset, the legacy CARAPACE_BUILTINS setting controls capture.
func stateSnippet(shell string, indent string, items ...string) string {
	value := os.Getenv(env.CARAPACE_STATE)
	switch value {
	case stateDisable:
		return ""
	case "":
		if !stateEnabledByBuiltins(shell) {
			return ""
		}
		value = stateBuiltins
	case stateEnable:
		value = stateBuiltins
	}

	var fragment string
	var err error
	if value == stateBuiltins {
		fragment, err = state.Setup(shell, items...)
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
