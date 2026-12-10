package conditions

import (
	"github.com/carapace-sh/carapace-bin/internal/condition"
	"github.com/carapace-sh/carapace-spec/pkg/macro"
	carapaceCondition "github.com/carapace-sh/carapace/pkg/condition"
)

var (
	MacroMap = macro.MacroMap[condition.Macro]{
		"Arch": condition.MacroV(carapaceCondition.Arch).
			WithDescription("checks if the given names contain current `runtime.GOARCH`").
			WithReference("https://pkg.go.dev/github.com/carapace-sh/carapace/pkg/condition#Arch"),
		"Os": condition.MacroV(carapaceCondition.Os).
			WithDescription("checks if the given names contain current `runtime.GOOS`").
			WithReference("https://pkg.go.dev/github.com/carapace-sh/carapace/pkg/condition#Os"),
		"Path": condition.MacroV(carapaceCondition.Executable).
			WithDescription("checks if any of the given executables are in PATH").
			WithReference("https://pkg.go.dev/github.com/carapace-sh/carapace/pkg/condition#Executable"),
	}
)
