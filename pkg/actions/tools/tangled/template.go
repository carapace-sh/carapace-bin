package tangled

import (
	"os/exec"
	"strings"

	"github.com/carapace-sh/carapace"
)

// ActionTemplates completes output templates
//
//	default (built-in default)
//	json (built-in json)
func ActionTemplates() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		vals := []string{
			"default", "built-in default",
			"json", "built-in json",
			"markdown", "built-in markdown",
		}
		seen := map[string]bool{"default": true, "json": true, "markdown": true}
		if output, err := exec.Command("tangled", "--quiet", "config", "list", "--include-defaults").Output(); err == nil {
			for _, line := range strings.Split(string(output), "\n") {
				if key, _, ok := strings.Cut(line, " = "); ok && strings.HasPrefix(key, "templates.") {
					name := strings.SplitN(strings.TrimPrefix(key, "templates."), ".", 2)[0]
					if name != "" && !seen[name] {
						seen[name] = true
						vals = append(vals, name, "configured in the user config")
					}
				}
			}
		}
		return carapace.ActionValuesDescribed(vals...)
	}).Tag("templates").UidF(Uid("template"))
}

// ActionConfigKeys completes configuration option names
//
//	ui.template
//	repo.default-knot
func ActionConfigKeys() carapace.Action {
	return carapace.ActionExecCommand("tangled", "--quiet", "config", "list", "--include-defaults")(func(output []byte) carapace.Action {
		vals := make([]string, 0)
		seen := map[string]bool{}
		for _, line := range strings.Split(string(output), "\n") {
			if key, _, ok := strings.Cut(line, " = "); ok && key != "" && !seen[key] {
				seen[key] = true
				vals = append(vals, key)
			}
		}
		return carapace.ActionValues(vals...)
	}).Tag("config keys").UidF(Uid("config-key"))
}
