# set paths = ['/tmp/carapace-snippet-fixtures/carapace/bin' $@paths]
use path
use runtime
use str
var carapace-state = (path:join "/run/user/1000" carapace state 1000 (to-string (num $pid)))
try {
  var carapace-ctx = (runtime:context)
  mkdir -p -m 700 $carapace-state 2>/dev/null
  print (str:join "\n" $carapace-ctx[builtins]) > (path:join $carapace-state builtins)
} catch { }


put example | each {|c|
    set edit:completion:arg-completer[$c] = {|@arg|
        with [E:CARAPACE_SHELL = 'elvish'] [E:CARAPACE_STATE_DIR = $carapace-state] {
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
        }
    }
}

