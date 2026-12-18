package shell

import (
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bridge/pkg/actions/bridge"
	"github.com/carapace-sh/carapace/pkg/state"
	"github.com/carapace-sh/carapace/pkg/style"
	"github.com/carapace-sh/carapace/pkg/uid"
)

// TODO support more shells

// uid resolves a shell state value host like the pkg/actions/shell
// actions of the carapace library, assuming the calling shell through
// CARAPACE_SHELL as scheme.
func uidF(host string, opts ...string) func(s string, _ uid.Context) (*url.URL, error) {
	return uid.UidF(os.Getenv("CARAPACE_SHELL"), host, opts...)
}

// ActionBuiltins completes shell builtins
//
//	echo
//	cd
func ActionBuiltins() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		action := carapace.ActionValues(readShellKey(state.Builtins)...)
		switch os.Getenv("CARAPACE_SHELL") {
		case "bash":
			action = action.Filter(".", ":", "[")
		case "fish":
			action = action.Filter("-", ".", ":", "[", "_")
		case "zsh":
			action = action.Filter("-", ".", ":", "[")
		}
		return action.UidF(uidF("builtin"))
	}).Tag("shell builtins")
}

// ActionFunctions completes shell functions
//
//	my_func
//	_my_private_func
func ActionFunctions(hidden bool) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		vals := readShellKey(state.Functions)
		if !hidden && !strings.HasPrefix(c.Value, "_") {
			vals = slices.DeleteFunc(vals, func(s string) bool { return strings.HasPrefix(s, "_") })
		}
		return carapace.ActionValues(vals...).StyleF(func(s string, sc style.Context) string {
			if strings.HasPrefix(s, "_") {
				return style.Dim
			}
			return style.Default
		}).UidF(uidF("function"))
	}).Tag("shell functions")
}

// ActionJobSpecs completes shell job specifications
//
//	%1
//	%2
func ActionJobSpecs() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionValues(readShellKey(state.Jobs)...).UidF(func(s string, _ uid.Context) (*url.URL, error) {
			return uidF("job")(strings.TrimPrefix(s, "%"), nil) // the % prefix is shell syntax, not part of the identifier
		})
	}).Tag("job specs")
}

// ActionAliases completes shell aliases
//
//	ll
//	la
func ActionAliases() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionValues(readShellKey(state.Aliases)...).UidF(uidF("alias"))
	}).Tag("shell aliases")
}

// ActionVariables completes shell variable names
//
//	PATH
//	HOME
func ActionVariables() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionValues(readShellKey(state.Variables)...).UidF(uidF("variable"))
	}).Tag("shell variables")
}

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
				ActionBuiltins(),
				ActionFunctions(false),
				ActionAliases(),
				carapace.ActionExecutables(),
				carapace.ActionFiles(),
			).ToA()
		default:
			return bridge.ActionCarapaceBin()
		}
	})
}
