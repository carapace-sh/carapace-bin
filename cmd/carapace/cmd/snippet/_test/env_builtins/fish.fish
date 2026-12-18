# fish_add_path "/tmp/carapace-snippet-fixtures/carapace/bin"

function get-env -d "get environment variable"; echo $$argv[1]; end
function set-env -d "set environment variable"; set -g -x $argv[1] $argv[2]; end
function unset-env -d "unset environment variable"; set -e $argv[1]; end

function _carapace_completer
  set --local --export CARAPACE_SHELL fish
  set --local _carapace_state "/run/user/1000/carapace/state/1000/"$fish_pid
  if mkdir -m 700 -p "$_carapace_state" 2>/dev/null
    alias | string replace -r '^alias ' '' | string split -f1 " " > "$_carapace_state/aliases"
    builtin --names > "$_carapace_state/builtins"
    functions --all > "$_carapace_state/functions"
    jobs 2>/dev/null | string replace -rf '^(\d+)\s+\S+\s+\S+\s+(running|stopped|suspended|continued).*' '%$1' > "$_carapace_state/jobs"
    set --names > "$_carapace_state/variables"
  end

  set --local data
  IFS='' set data (echo (commandline -cp)'' | sed "s/ \$/ ''/" | CARAPACE_STATE_DIR="$_carapace_state" xargs carapace $argv[1] fish 2>/dev/null)
  if [ $status -eq 1 ]
    IFS='' set data (echo (commandline -cp)"'" | sed "s/ \$/ ''/" | CARAPACE_STATE_DIR="$_carapace_state" xargs carapace $argv[1] fish 2>/dev/null)
    if [ $status -eq 1 ]
      IFS='' set data (echo (commandline -cp)'"' | sed "s/ \$/ ''/" | CARAPACE_STATE_DIR="$_carapace_state" xargs carapace $argv[1] fish 2>/dev/null)
    end
  end
  echo $data
end

complete -e example
complete -c example -f -a '(_carapace_completer example)'

