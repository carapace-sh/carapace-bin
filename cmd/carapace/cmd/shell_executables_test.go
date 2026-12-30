package cmd

import (
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/sandbox"
	"github.com/carapace-sh/carapace/pkg/style"
)

// command/eval/exec delegate further arguments to the completer of the
// invoked command, matching the shell's own behavior.
func TestActionExecutablesDelegation(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace-bin/cmd/carapace")(func(s *sandbox.Sandbox) {
		s.Env("CARAPACE_BUILTINS", "bash") // enable the shell builtin completers, otherwise the registry drops them
		for _, completer := range []string{"command", "eval", "exec"} {
			s.Run(completer, "export", completer, "git", "checko").
				Expect(carapace.Batch(
					carapace.ActionValuesDescribed(
						"checkout", "Switch branches or restore working tree files",
					).Style(style.Blue).
						Tag("main commands"),
					carapace.ActionValuesDescribed(
						"checkout-index", "Copy files from the index to the working tree",
					).Style(style.Of(style.Dim, style.Yellow)).
						Tag("low-level manipulator commands"),
				).ToA().
					Usage("carapace [flags] [COMPLETER] [bash|elvish|fish|nushell|oil|powershell|tcsh|xonsh|zsh]")) // TODO fix usage
		}
	})
}

// type/hash/complete take command names in every position: further
// arguments still complete names instead of delegating to the registry.
func TestActionExecutablesNames(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace-bin/cmd/carapace")(func(s *sandbox.Sandbox) {
		s.Files("fileB", "")
		s.ClearCache()
		s.Env("CARAPACE_BUILTINS", "bash") // enable the shell builtin completers, otherwise the registry drops them

		ctx := carapace.NewContext()
		ctx.Dir = s.Dir() // the style depends on file existence within the sandbox

		for _, completer := range []string{"type", "hash", "complete"} {
			// further arguments complete names: a `git` argument would
			// yield the git completer's completions when delegated
			s.Run(completer, "export", completer, "git", "fileB").
				Expect(carapace.ActionStyledValues(
					"fileB", style.ForPath("fileB", ctx),
				).Tag("files").NoSpace('/').Removable('/').
					Usage("carapace [flags] [COMPLETER] [bash|elvish|fish|nushell|oil|powershell|tcsh|xonsh|zsh]")) // TODO fix usage
		}
	})
}
