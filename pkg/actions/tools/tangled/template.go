package tangled

import (
	"os/exec"
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/style"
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

// ActionConfig completes a configuration option as KEY=VALUE
//
//	ui.color=never
//
// ActionConfig completes a configuration option as KEY=VALUE
//
//	ui.color=never
//	ui.template=json
//	colors."state open"=green
func ActionConfig() carapace.Action {
	return carapace.ActionMultiPartsN("=", 2, func(c carapace.Context) carapace.Action {
		switch len(c.Parts) {
		case 0:
			return ActionConfigKeys().NoSpace()
		default:
			switch key := c.Parts[0]; {
			case key == "api.appview":
				return carapace.ActionValues("https://api.tangled.org")
			case key == "ui.color":
				return carapace.ActionValues("always", "auto", "never").StyleF(style.ForKeyword)
			case key == "ui.graphics":
				return carapace.ActionValues("auto", "kitty", "none").StyleF(style.ForKeyword)
			case key == "ui.hyperlinks":
				return carapace.ActionValues("always", "auto", "never").StyleF(style.ForKeyword)
			case key == "ui.interactive":
				return carapace.ActionValues("always", "auto", "never").StyleF(style.ForKeyword)
			case key == "ui.template":
				return ActionTemplates()
			case key == "web.url":
				return carapace.ActionValues("https://tangled.org")
			case key == "write.backoff":
				return carapace.ActionValues("constant", "exponential", "none").StyleF(style.ForKeyword)
			case key == "write.on-attest-failure":
				return carapace.ActionValues("defer", "keep", "rollback").StyleF(style.ForKeyword)
			case strings.HasPrefix(key, "colors."):
				return carapace.ActionStyledValues(
					"black", style.Black,
					"blue", style.Blue,
					"bright black", style.BrightBlack,
					"bright blue", style.BrightBlue,
					"bright cyan", style.BrightCyan,
					"bright green", style.BrightGreen,
					"bright magenta", style.BrightMagenta,
					"bright red", style.BrightRed,
					"bright white", style.BrightWhite,
					"bright yellow", style.BrightYellow,
					"cyan", style.Cyan,
					"default", style.Default,
					"green", style.Green,
					"magenta", style.Magenta,
					"red", style.Red,
					"white", style.White,
					"yellow", style.Yellow,
				)
			case strings.HasPrefix(key, "template-aliases."), strings.HasPrefix(key, "templates."):
				return actionTemplateConfigValue(key)
			default:
				return carapace.ActionValues()
			}
		}
	})
}

// ActionConfigKeys completes configuration option names
