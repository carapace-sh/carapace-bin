package snippet

import (
	"fmt"
	"slices"
	"strings"

	"github.com/carapace-sh/carapace-bin/pkg/env"
	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/pkg/state"
)

func Fish(completers []string) string {
	builtins, stateEnv := "", ""
	if slices.Contains(env.Builtins(), "fish") {
		if fragment := stateSnippet("fish", "  ", state.Aliases, state.Builtins, state.Functions, state.Jobs, state.Variables); fragment != "" {
			builtins = fragment + "\n"
			stateEnv = ` CARAPACE_STATE_DIR="$_carapace_state"`
		}
	}

	snippet := `%[1]v%[2]v

function _carapace_completer
  set --local --export CARAPACE_SHELL fish
%[3]v  set --local data
  IFS='' set data (echo (commandline -cp)'' | sed "s/ \$/ ''/" |%[4]v xargs carapace $argv[1] fish 2>/dev/null)
  if [ $status -eq 1 ]
    IFS='' set data (echo (commandline -cp)"'" | sed "s/ \$/ ''/" |%[4]v xargs carapace $argv[1] fish 2>/dev/null)
    if [ $status -eq 1 ]
      IFS='' set data (echo (commandline -cp)'"' | sed "s/ \$/ ''/" |%[4]v xargs carapace $argv[1] fish 2>/dev/null)
    end
  end
  echo $data
end

%[5]v
`
	complete := make([]string, 0, len(completers)*2)
	for _, completer := range completers {
		name := shlex.Quote(completer, shlex.Fish)
		complete = append(complete,
			fmt.Sprintf(`complete -e %v`, name),
			fmt.Sprintf(`complete -c %v -f -a '(_carapace_completer %v)'`, name, name),
		)
	}
	return fmt.Sprintf(snippet, pathSnippet("fish"), envSnippet("fish"), builtins, stateEnv, strings.Join(complete, "\n"))
}
