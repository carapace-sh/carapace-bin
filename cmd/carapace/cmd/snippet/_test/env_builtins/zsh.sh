# export PATH="/tmp/carapace-snippet-fixtures/carapace/bin:$PATH"

get-env () { echo "${(P)1}"; }
set-env () { export "$1=$2"; }
unset-env () { unset "$1"; }

function _carapace_completer {
  local command="$(basename $words[1])"
  local compline=${words[@]:0:$CURRENT}
  local IFS=$'\n'
  local lines

  declare -x CARAPACE_COMPLINE="${words}"
  declare -x CARAPACE_SHELL=zsh
  local _carapace_state="/run/user/1000/carapace/state/1000/$$"
  if mkdir -m 700 -p "$_carapace_state" 2>/dev/null; then
    hash -d > "$_carapace_state/hashdirs" 2>/dev/null
    print -l ${(k)aliases} > "$_carapace_state/aliases"
    print -roC1 -- ${(k)builtins} > "$_carapace_state/builtins"
    print -l ${(ok)functions} > "$_carapace_state/functions"
    print -l ${${(k)jobtexts}/#/%} > "$_carapace_state/jobs" 2>/dev/null
    print -l ${(ok)parameters} > "$_carapace_state/variables"
  fi


  # shellcheck disable=SC2086,SC2154,SC2155
  lines="$(echo "${compline}''" | CARAPACE_STATE_DIR="${_carapace_state}" xargs carapace "${command}" zsh 2>/dev/null)"
  if [ $? -eq 1 ]; then
    lines="$(echo "${compline}'" | CARAPACE_STATE_DIR="${_carapace_state}" xargs carapace "${command}" zsh 2>/dev/null)"
    if [ $? -eq 1 ]; then
      lines="$(echo "${compline}\"" | CARAPACE_STATE_DIR="${_carapace_state}" xargs carapace "${command}" zsh 2>/dev/null)"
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

compdef _carapace_completer example

