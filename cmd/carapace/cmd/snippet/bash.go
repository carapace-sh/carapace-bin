package snippet

import (
	"fmt"
	"slices"

	"github.com/carapace-sh/carapace-bin/pkg/env"
	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/pkg/state"
)

func bashCompleter(captureBuiltins bool) string {
	builtins, stateEnv := "", ""
	if captureBuiltins {
		if fragment := stateSnippet("bash", "  ", state.Aliases, state.Builtins, state.Functions, state.Jobs, state.Variables); fragment != "" {
			builtins = fragment + "\n"
			stateEnv = ` CARAPACE_STATE_DIR="${_carapace_state}"`
		}
	}

	return fmt.Sprintf(`_carapace_completer() {
  export COMP_LINE
  export COMP_POINT
  export COMP_TYPE
  export COMP_WORDBREAKS

  declare -x CARAPACE_SHELL=bash
%v
  local command="${COMP_WORDS[0]}" nospace data compline="${COMP_LINE:0:${COMP_POINT}}"

  data=$(echo "${compline}''" |%[2]v xargs carapace "${command}" bash 2>/dev/null)
  if [ $? -eq 1 ]; then
    data=$(echo "${compline}'" |%[2]v xargs carapace "${command}" bash 2>/dev/null)
    if [ $? -eq 1 ]; then
    	data=$(echo "${compline}\"" |%[2]v xargs carapace "${command}" bash 2>/dev/null)
    fi
  fi

  IFS=$'\001' read -r -d '' nospace data <<<"${data}"
  mapfile -t COMPREPLY < <(echo "${data}")
  unset COMPREPLY[-1]

  [ "${nospace}" = true ] && compopt -o nospace
  local IFS=$'\n'
  [[ "${COMPREPLY[*]}" == "" ]] && COMPREPLY=() # fix for mapfile creating a non-empty array from empty command output
}
`, builtins, stateEnv)
}

func Bash(completers []string) string {
	capture := slices.Contains(env.Builtins(), "bash")
	return fmt.Sprintf(`[[ ${BASH_VERSION:-} == 3.* ]] && { printf 'Error: legacy bash is not supported\n' >&2; return 1; }
%v%v

%v
complete -o noquote -F _carapace_completer %v
`, pathSnippet("bash"), envSnippet("bash"), bashCompleter(capture), shlex.Join(completers, shlex.Bash))
}
