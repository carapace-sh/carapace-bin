package snippet

import (
	"fmt"
	"slices"

	"github.com/carapace-sh/carapace-bin/pkg/env"
	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/pkg/state"
)

func Oil(completers []string) string {
	builtins, stateEnv := "", ""
	if slices.Contains(env.Builtins(), "oil") {
		if fragment := stateSnippet("oil", "  ", state.Aliases, state.Builtins, state.Functions, state.Jobs, state.Variables); fragment != "" {
			builtins = fragment + "\n"
			stateEnv = ` CARAPACE_STATE_DIR="${_carapace_state}"`
		}
	}

	return fmt.Sprintf(`%[1]v%[2]v

_carapace_completer() {
  declare -x CARAPACE_SHELL=oil
%[3]v
  local command="${COMP_WORDS[0]}"
  local compline="${COMP_LINE:0:${COMP_POINT}}"
  local IFS=$'\n'
  mapfile -t COMPREPLY < <(echo "$compline" | sed -e "s/ \$/ ''/" -e 's/"/\"/g' |%[4]v xargs carapace "${command}" oil)
  [[ "${COMPREPLY[@]}" == "" ]] && COMPREPLY=() # fix for mapfile creating a non-empty array from empty command output
  [[ ${COMPREPLY[0]} == *[/=@:.,$'\001'] ]] && compopt -o nospace
  # TODO use mapfile
  # shellcheck disable=SC2206
  [[ ${#COMPREPLY[@]} -eq 1 ]] && COMPREPLY=(${COMPREPLY[@]%%$'\001'})
}

complete -F _carapace_completer %[5]v
`, pathSnippet("oil"), envSnippet("oil"), builtins, stateEnv, shlex.Join(completers, shlex.Oil))
}
