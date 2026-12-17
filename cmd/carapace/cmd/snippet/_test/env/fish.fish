# fish_add_path "/tmp/carapace-snippet-fixtures/carapace/bin"

function get-env -d "get environment variable"; echo $$argv[1]; end
function set-env -d "set environment variable"; set -g -x $argv[1] $argv[2]; end
function unset-env -d "unset environment variable"; set -e $argv[1]; end

function _carapace_completer
  set --local --export CARAPACE_SHELL fish
  CARAPACE_COMPLINE="$(commandline -cp)" carapace $argv[1] fish 2>/dev/null
end

complete -e example
complete -c example -f -a '(_carapace_completer example)'

