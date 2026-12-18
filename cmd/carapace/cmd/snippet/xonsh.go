package snippet

import (
	"fmt"
	"slices"
	"strings"

	"github.com/carapace-sh/carapace-bin/pkg/env"
	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/pkg/state"
)

// Xonsh creates a generic completer (not lazy).
// Name overlaps with specific `carapace` completer but that shouldn't be an issue.
func Xonsh(completers []string) string {
	builtins, carapaceEnv := "", "    carapace_env = {'CARAPACE_SHELL': 'xonsh'}\n"
	if slices.Contains(env.Builtins(), "xonsh") {
		if fragment := stateSnippet("xonsh", "    ", state.Aliases, state.Builtins, state.Functions, state.Variables); fragment != "" {
			builtins = fragment
			carapaceEnv = "    carapace_env = {'CARAPACE_SHELL': 'xonsh', 'CARAPACE_STATE_DIR': carapace_state}\n"
		}
	}

	snippet := `from xonsh.completers.completer import add_one_completer
from xonsh.completers.tools import contextual_command_completer
import os

%[1]v%[2]v

@contextual_command_completer
def _carapace_completer(context):
    """carapace completer"""
    from json import loads
    from xonsh.completers.tools import sub_proc_get_output, RichCompletion

    if context.command not in [%[3]v]:
        return

    def fix_prefix(s):
        """quick fix for partially quoted prefix completion ('prefix',<TAB>)"""
        return s.translate(str.maketrans('', '', '\'"'))

%[4]v%[5]v    output, _ = sub_proc_get_output(
        'carapace', context.command, 'xonsh', *[a.value for a in context.args], fix_prefix(context.prefix),
        **carapace_env,
    )

    try:
        result = {RichCompletion(c["Value"], display=c["Display"], description=c["Description"], prefix_len=len(context.raw_prefix), append_closing_quote=False, style=c["Style"]) for c in loads(output)}
    except:
        result = {}
    if len(result) == 0:
        result = {RichCompletion(context.prefix, display=context.prefix, description='', prefix_len=len(context.raw_prefix), append_closing_quote=False)}
    return result

add_one_completer('carapace', _carapace_completer, 'start')
`
	complete := make([]string, len(completers))
	for index, completer := range completers {
		complete[index] = fmt.Sprintf(`'%v'`, shlex.Escape(completer, shlex.Xonsh))
	}
	return fmt.Sprintf(snippet, pathSnippet("xonsh"), envSnippet("xonsh"), strings.Join(complete, ", "), carapaceEnv, builtins)
}
