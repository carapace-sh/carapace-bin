package snippet

import (
	"fmt"
	"slices"
	"strings"

	"github.com/carapace-sh/carapace-bin/pkg/env"
	shlex "github.com/carapace-sh/carapace-shlex/v2"
)

func Fish(completers []string) string {
	builtins := ""
	if slices.Contains(env.Builtins(), "fish") {
		builtins = stateSnippet("fish", `alias | string replace -r 'alias ' '' | string replace -r '=.*' '' > "$_carapace_state/aliases"
builtin --names > "$_carapace_state/builtins"
functions --all > "$_carapace_state/functions"
jobs 2>/dev/null | string match -r '^\d+\s+\d+\s+(running|stopped|suspended|continued)' | string replace -r '^(\d+).*' '%%$1' > "$_carapace_state/jobs"
set --names > "$_carapace_state/variables"`, "  ") + "\n"
	}

	snippet := `%v%v

function _carapace_completer
  set --local --export CARAPACE_SHELL fish
%v  set --local data
  IFS='' set data (echo (commandline -cp)'' | sed "s/ \$/ ''/" | xargs carapace $argv[1] fish 2>/dev/null)
  if [ $status -eq 1 ]
    IFS='' set data (echo (commandline -cp)"'" | sed "s/ \$/ ''/" | xargs carapace $argv[1] fish 2>/dev/null)
    if [ $status -eq 1 ]
      IFS='' set data (echo (commandline -cp)'"' | sed "s/ \$/ ''/" | xargs carapace $argv[1] fish 2>/dev/null)
    end
  end
  echo $data
end

%v
`
	complete := make([]string, 0, len(completers)*2)
	for _, completer := range completers {
		name := shlex.Quote(completer, shlex.Fish)
		complete = append(complete,
			fmt.Sprintf(`complete -e %v`, name),
			fmt.Sprintf(`complete -c %v -f -a '(_carapace_completer %v)'`, name, name),
		)
	}
	return fmt.Sprintf(snippet, pathSnippet("fish"), envSnippet("fish"), builtins, strings.Join(complete, "\n"))
}
