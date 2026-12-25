package shell

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bridge/pkg/actions/bridge"
	shell "github.com/carapace-sh/carapace/pkg/actions/shell"
)

// ActionExecutables completes builtins, functions, and commands
//
//	ls
//	grep
func ActionExecutables() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		switch len(c.Args) {
		case 0:
			return carapace.Batch(
				// TODO which order?
				shell.ActionBuiltins(),
				shell.ActionFunctions(false),
				shell.ActionAliases(),
				carapace.ActionExecutables(),
				carapace.ActionFiles(),
			).ToA()
		default:
			return bridge.ActionCarapaceBin()
		}
	})
}
