package snippet

import (
	"fmt"
	"slices"

	"github.com/carapace-sh/carapace-bin/pkg/env"
	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/pkg/state"
)

func BashBle(completers []string) string {
	builtins := env.Builtins()
	capture := slices.Contains(builtins, "bash") || slices.Contains(builtins, "bash-ble")

	fragment, stateEnv := "", ""
	if capture {
		if f := stateSnippet("bash-ble", "    ", state.Aliases, state.Builtins, state.Functions, state.Jobs, state.Variables); f != "" {
			fragment = f
			stateEnv = ` CARAPACE_STATE_DIR="${_carapace_state}"`
		}
	}

	return fmt.Sprintf(`[[ ${BASH_VERSION:-} == 3.* ]] && { printf 'Error: legacy bash is not supported\n' >&2; return 1; }
%v

%v
_carapace_completer_ble() {
  if [[ ${BLE_ATTACHED-} ]]; then
    [[ :$comp_type: == *:auto:* ]] && return

    compopt -o ble/no-default
    bleopt complete_menu_style=desc

    declare -x CARAPACE_SHELL=bash-ble
%v    local command="${COMP_WORDS[0]}"
    local compline="${COMP_LINE:0:${COMP_POINT}}"
    local IFS=$'\n'
    local c
    mapfile -t c < <(echo "$compline" | sed -e "s/ \$/ ''/" -e 's/"/\"/g' |%[4]v xargs carapace "${command}" bash-ble)
    [[ "${c[*]}" == "" ]] && c=() # fix for mapfile creating a non-empty array from empty command output

    local cand
    for cand in "${c[@]}"; do
      [ ! -z "$cand" ] && ble/complete/cand/yield mandb "${cand%%$'\t'*}" "${cand##*$'\t'}"
    done
  else
    _carapace_completer
  fi
}

complete -F _carapace_completer_ble %v
`, pathSnippet("bash-ble"), bashCompleter(capture), fragment, stateEnv, shlex.Join(completers, shlex.Bash))
}
