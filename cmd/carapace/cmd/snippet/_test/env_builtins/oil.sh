# export PATH="/tmp/carapace-snippet-fixtures/carapace/bin:$PATH"

get-env () { echo "${!1}"; }
set-env () { export "$1=$2"; }
unset-env () { unset "$1"; }

_carapace_completer() {
  declare -x CARAPACE_SHELL=oil
  local _carapace_state="${XDG_RUNTIME_DIR:-${TMPDIR:-/tmp}}/carapace/state/${UID:-$(id -u)}/$$"
  if mkdir -m 700 -p "$_carapace_state" 2>/dev/null && [ -O "$_carapace_state" ] && [ ! -L "$_carapace_state" ]; then
    export CARAPACE_SHELL_STATE="$_carapace_state"
    alias | sed 's/alias //' | sed 's/=.*//' > "$_carapace_state/aliases"
    compgen -b > "$_carapace_state/builtins"
    compgen -A function > "$_carapace_state/functions"
    jobs 2>/dev/null | while read -r line; do [[ $line =~ \[([0-9]+)\] ]] && echo "%%${BASH_REMATCH[1]}"; done > "$_carapace_state/jobs"
    compgen -v > "$_carapace_state/variables"
  else
    unset CARAPACE_SHELL_STATE
  fi
  

  local command="${COMP_WORDS[0]}"
  local compline="${COMP_LINE:0:${COMP_POINT}}"
  local IFS=$'\n'
  mapfile -t COMPREPLY < <(echo "$compline" | sed -e "s/ \$/ ''/" -e 's/"/\"/g' | xargs carapace "${command}" oil)
  [[ "${COMPREPLY[@]}" == "" ]] && COMPREPLY=() # fix for mapfile creating a non-empty array from empty command output
  [[ ${COMPREPLY[0]} == *[/=@:.,$'\001'] ]] && compopt -o nospace
  # TODO use mapfile
  # shellcheck disable=SC2206
  [[ ${#COMPREPLY[@]} -eq 1 ]] && COMPREPLY=(${COMPREPLY[@]%$'\001'})
}

complete -F _carapace_completer example

