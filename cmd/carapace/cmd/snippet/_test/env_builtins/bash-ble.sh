[[ ${BASH_VERSION:-} == 3.* ]] && { printf 'Error: legacy bash is not supported\n' >&2; return 1; }
# export PATH="/tmp/carapace-snippet-fixtures/carapace/bin:$PATH"

_carapace_completer() {
  export COMP_LINE
  export COMP_POINT
  export COMP_TYPE
  export COMP_WORDBREAKS

  declare -x CARAPACE_SHELL=bash
  local _carapace_state="/run/user/1000/carapace/state/1000/$$"
  if mkdir -m 700 -p "$_carapace_state" 2>/dev/null; then
    compgen -a > "$_carapace_state/aliases"
    compgen -b > "$_carapace_state/builtins"
    compgen -A function > "$_carapace_state/functions"
    jobs 2>/dev/null | while read -r line; do [[ $line =~ \[([0-9]+)\] ]] && echo "%${BASH_REMATCH[1]}"; done > "$_carapace_state/jobs"
    compgen -v > "$_carapace_state/variables"
  fi


  local command="${COMP_WORDS[0]}" nospace data compline="${COMP_LINE:0:${COMP_POINT}}"

  data=$(echo "${compline}''" | CARAPACE_STATE_DIR="${_carapace_state}" xargs carapace "${command}" bash 2>/dev/null)
  if [ $? -eq 1 ]; then
    data=$(echo "${compline}'" | CARAPACE_STATE_DIR="${_carapace_state}" xargs carapace "${command}" bash 2>/dev/null)
    if [ $? -eq 1 ]; then
    	data=$(echo "${compline}\"" | CARAPACE_STATE_DIR="${_carapace_state}" xargs carapace "${command}" bash 2>/dev/null)
    fi
  fi

  IFS=$'\001' read -r -d '' nospace data <<<"${data}"
  mapfile -t COMPREPLY < <(echo "${data}")
  unset COMPREPLY[-1]

  [ "${nospace}" = true ] && compopt -o nospace
  local IFS=$'\n'
  [[ "${COMPREPLY[*]}" == "" ]] && COMPREPLY=() # fix for mapfile creating a non-empty array from empty command output
}

_carapace_completer_ble() {
  if [[ ${BLE_ATTACHED-} ]]; then
    [[ :$comp_type: == *:auto:* ]] && return

    compopt -o ble/no-default
    bleopt complete_menu_style=desc

    declare -x CARAPACE_SHELL=bash-ble
    local _carapace_state="/run/user/1000/carapace/state/1000/$$"
    if mkdir -m 700 -p "$_carapace_state" 2>/dev/null; then
      compgen -a > "$_carapace_state/aliases"
      compgen -b > "$_carapace_state/builtins"
      compgen -A function > "$_carapace_state/functions"
      jobs 2>/dev/null | while read -r line; do [[ $line =~ \[([0-9]+)\] ]] && echo "%${BASH_REMATCH[1]}"; done > "$_carapace_state/jobs"
      compgen -v > "$_carapace_state/variables"
    fi
    local command="${COMP_WORDS[0]}"
    local compline="${COMP_LINE:0:${COMP_POINT}}"
    local IFS=$'\n'
    local c
    mapfile -t c < <(echo "$compline" | sed -e "s/ \$/ ''/" -e 's/"/\"/g' | CARAPACE_STATE_DIR="${_carapace_state}" xargs carapace "${command}" bash-ble)
    [[ "${c[*]}" == "" ]] && c=() # fix for mapfile creating a non-empty array from empty command output

    local cand
    for cand in "${c[@]}"; do
      [ ! -z "$cand" ] && ble/complete/cand/yield mandb "${cand%$'\t'*}" "${cand##*$'\t'}"
    done
  else
    _carapace_completer
  fi
}

complete -F _carapace_completer_ble example

