# fish_add_path "/tmp/carapace-snippet-fixtures/carapace/bin"

function _carapace_completer
  set --local --export CARAPACE_SHELL fish
  CARAPACE_COMPLINE="$(commandline -cp)" carapace $argv[1] fish 2>/dev/null
end

complete -e example
complete -c example -f -a '(_carapace_completer example)'

