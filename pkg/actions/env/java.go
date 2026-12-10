package env

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/condition"
)

func init() {
	knownVariables["java"] = func() variables {
		return variables{
			Condition: condition.Executable("java"),
			Variables: map[string]string{
				"JAVA_HOME": "JDK installation directory",
			},
			VariableCompletion: map[string]carapace.Action{
				"JAVA_HOME": carapace.ActionDirectories(),
			},
		}
	}
}
