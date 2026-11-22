package snippet

import (
	"fmt"
	"runtime"
	"slices"

	"github.com/carapace-sh/carapace-bin/pkg/env"
	shlex "github.com/carapace-sh/carapace-shlex/v2"
	"github.com/carapace-sh/carapace/pkg/state"
)

func Elvish(completers []string) string {
	windowsSnippet := ""
	if runtime.GOOS == "windows" {
		windowsSnippet = "\n    set edit:completion:arg-completer[$c.exe] = $edit:completion:arg-completer[$c]\n"
	}

	envVars := "[E:CARAPACE_SHELL = 'elvish']"
	pathImport := ""
	if slices.Contains(env.Builtins(), "elvish") {
		if fragment := stateSnippet("elvish", "", state.Builtins); fragment != "" {
			// the elvish fragment requires "use path", "use runtime" and "use str" at the top level
			pathImport = "\nuse path\nuse runtime\nuse str\n" + fragment
			envVars = "[E:CARAPACE_SHELL = 'elvish'] [E:CARAPACE_STATE_DIR = $carapace-state]"
		}
	}

	snippet := `%v%v

put %v | each {|c|
    set edit:completion:arg-completer[$c] = {|@arg|
        with %v {
            carapace $c elvish (all $arg) | from-json | each {|completion|
    		put $completion[Messages] | all (one) | each {|m|
    			edit:notify (styled "error: " red)$m
    		}
    		if (not-eq $completion[Usage] "") {
    			edit:notify (styled "usage: " $completion[DescriptionStyle])$completion[Usage]
    		}
    		put $completion[Candidates] | all (one) | peach {|c|
    			if (eq $c[Description] "") {
    		    	edit:complex-candidate $c[Value] &display=(styled $c[Display] $c[Style]) &code-suffix=$c[CodeSuffix]
    			} else {
    		    	edit:complex-candidate $c[Value] &display=(styled $c[Display] $c[Style])(styled " " $completion[DescriptionStyle]" bg-default")(styled "("$c[Description]")" $completion[DescriptionStyle]) &code-suffix=$c[CodeSuffix]
    			}
    		}
            }
        }%v
    }
}
`

	return fmt.Sprintf(snippet, pathSnippet("elvish"), pathImport, shlex.Join(completers, shlex.Elvish), envVars, windowsSnippet)
}
