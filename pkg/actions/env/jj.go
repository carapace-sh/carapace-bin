package env

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bridge/pkg/actions/bridge"
	"github.com/carapace-sh/carapace/pkg/condition"
)

func init() {
	knownVariables["jj"] = func() variables {
		return variables{
			Condition: condition.Executable("jj"),
			Variables: map[string]string{
				"JJ_CONFIG": "The location of the jj config file",
				"JJ_EDITOR": "The default editor",
			},
			VariableCompletion: map[string]carapace.Action{
				"JJ_CONFIG": carapace.ActionFiles(),
				"JJ_EDITOR": bridge.ActionCarapaceBin().Split(),
			},
		}
	}
}
