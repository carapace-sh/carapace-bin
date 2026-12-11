# fish_add_path "/tmp/carapace-snippet-fixtures/carapace/bin"

function get-env -d "get environment variable"; echo $$argv[1]; end
function set-env -d "set environment variable"; set -g -x $argv[1] $argv[2]; end
function unset-env -d "unset environment variable"; set -e $argv[1]; end

function _carapace_completer
  set --local --export CARAPACE_SHELL fish
  set --local _carapace_base ""
  if set -q XDG_RUNTIME_DIR; and test -d "$XDG_RUNTIME_DIR"; and test -O "$XDG_RUNTIME_DIR"; and not test -L "$XDG_RUNTIME_DIR"
    set _carapace_base "$XDG_RUNTIME_DIR"
  else
    set _carapace_base (set -q TMPDIR; and echo $TMPDIR; or echo /tmp)
  end
  set --local _carapace_state "$_carapace_base/carapace/state/"(id -u)"/"(string replace -r '.*\.' '' -- %self)
  if mkdir -m 700 -p "$_carapace_state" 2>/dev/null; and test -O "$_carapace_state"; and not test -L "$_carapace_state"
    set --local --export CARAPACE_SHELL_STATE "$_carapace_state"
    alias | string replace -r 'alias ' '' | string replace -r '=.*' '' > "$_carapace_state/aliases"
    builtin --names > "$_carapace_state/builtins"
    functions --all > "$_carapace_state/functions"
    jobs 2>/dev/null | string match -r '^\d+\s+\d+\s+(running|stopped|suspended|continued)' | string replace -r '^(\d+).*' '%%$1' > "$_carapace_state/jobs"
    set --names > "$_carapace_state/variables"
  else
    set -e CARAPACE_SHELL_STATE
  end
  
  set --local data
  IFS='' set data (echo (commandline -cp)'' | sed "s/ \$/ ''/" | xargs carapace $argv[1] fish 2>/dev/null)
  if [ $status -eq 1 ]
    IFS='' set data (echo (commandline -cp)"'" | sed "s/ \$/ ''/" | xargs carapace $argv[1] fish 2>/dev/null)
    if [ $status -eq 1 ]
      IFS='' set data (echo (commandline -cp)'"' | sed "s/ \$/ ''/" | xargs carapace $argv[1] fish 2>/dev/null)
    end
  end
  echo $data
end

complete -e example
complete -c example -f -a '(_carapace_completer example)'

