package snippet

import (
	"fmt"
	"slices"

	"github.com/carapace-sh/carapace-bin/pkg/env"
	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/pkg/state"
)

func Zsh(completers []string) string {
	builtins, stateEnv := "", ""
	if slices.Contains(env.Builtins(), "zsh") {
		if fragment := stateSnippet("zsh", "  ", state.NamedDirectories, state.Aliases, state.Builtins, state.Functions, state.Jobs, state.Variables); fragment != "" {
			builtins = fragment + "\n"
			stateEnv = ` CARAPACE_STATE_DIR="${_carapace_state}"`
		}
	}

	return fmt.Sprintf(`%[1]v%[2]v

function _carapace_completer {
  local command="$(basename $words[1])"
  local compline=${words[@]:0:$CURRENT}
  local IFS=$'\n'
  local lines

  declare -x CARAPACE_COMPLINE="${words}"
  declare -x CARAPACE_SHELL=zsh
%[3]v
  # shellcheck disable=SC2086,SC2154,SC2155
  lines="$(echo "${compline}''" |%[4]v xargs carapace "${command}" zsh 2>/dev/null)"
  if [ $? -eq 1 ]; then
    lines="$(echo "${compline}'" |%[4]v xargs carapace "${command}" zsh 2>/dev/null)"
    if [ $? -eq 1 ]; then
      lines="$(echo "${compline}\"" |%[4]v xargs carapace "${command}" zsh 2>/dev/null)"
    fi
  fi

  local zstyle message noprefix data
  IFS=$'\001' read -r -d '' zstyle message noprefix data <<<"${lines}"
  # shellcheck disable=SC2154
  zstyle ":completion:${curcontext}:*" list-colors "${zstyle}"
  zstyle ":completion:${curcontext}:*" group-name ''
  [ -z "$message" ] || _message -r "${message}"
  [[ "${noprefix}" = "true" ]] && compstate[insert]=menu

  local block tag suffix displays values displaysArr valuesArr
  while IFS=$'\002' read -r -d $'\002' block; do
    IFS=$'\003' read -r -d '' tag suffix displays values <<<"${block}"
    # shellcheck disable=SC2034
    IFS=$'\n' read -r -d $'\004' -A displaysArr <<<"${displays}"$'\004'
    IFS=$'\n' read -r -d $'\004' -A valuesArr <<<"${values}"$'\004'

    if [[ -z "${suffix}" ]]; then
      _describe -t "${tag}" "${tag}" displaysArr valuesArr -Q -S ''
    else
      _describe -t "${tag}" "${tag}" displaysArr valuesArr -Q -S "${suffix}" -r ' '
    fi
  done <<<"${data}"
}

compdef _carapace_completer %[5]v
`, pathSnippet("zsh"), envSnippet("zsh"), builtins, stateEnv, shlex.Join(completers, shlex.Zsh))
}
