package env

import (
	"github.com/carapace-sh/carapace"
	carapacebin "github.com/carapace-sh/carapace-bin/pkg/actions/tools/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/env"
	"github.com/carapace-sh/carapace-bridge/pkg/actions/bridge"
	"github.com/carapace-sh/carapace/pkg/style"
)

func init() {
	knownVariables["carapace"] = func() variables {
		_bool := carapace.ActionValuesDescribed("0", "disabled", "1", "enabled").StyleF(style.ForKeyword)
		return variables{
			Variables: map[string]string{
				// carapace
				"CARAPACE_COLOR":              "enable color",
				"CARAPACE_COMPLINE":           "current command line",
				"CARAPACE_COVERDIR":           "coverage directory for sandbox tests",
				"CARAPACE_EDITOR":             "editor to use",
				"CARAPACE_ENV":                "register get-env, set-env and unset-env",
				"CARAPACE_DESCRIPTION_LENGTH": "maximum description length",
				"CARAPACE_HIDDEN":             "show hidden commands/flags",
				"CARAPACE_LENIENT":            "allow unknown flags",
				"CARAPACE_LOG":                "enable logging",
				"CARAPACE_MATCH":              "match case insensitive",
				"CARAPACE_MERGEFLAGS":         "merge flags to single tag group",
				"CARAPACE_NOSPACE":            "nospace suffixes",
				"CARAPACE_SANDBOX":            "mock context for sandbox tests",
				"CARAPACE_STATE_DIR":          "directory provided by the calling shell for state files",
				"CARAPACE_TOOLTIP":            "enable tooltip style",
				"CARAPACE_UNFILTERED":         "skip the final filtering step",
				"CARAPACE_ZSH_STYLE_LIMIT":    "max values to style in zsh",
				// carapace-bin
				"CARAPACE_EXCLUDES": "internal completers to exclude",
				"CARAPACE_BRIDGES":  "implicit bridges",
				"CARAPACE_BUILTINS": "enabled shell builtin groups",
				"CARAPACE_STATE":    "shell state items to capture",
			},
			VariableCompletion: map[string]carapace.Action{
				// carapace
				"CARAPACE_COLOR":              _bool,
				"CARAPACE_COMPLINE":           bridge.ActionCarapaceBin().Split(),
				"CARAPACE_COVERDIR":           carapace.ActionDirectories(),
				"CARAPACE_DESCRIPTION_LENGTH": carapace.ActionValues(),
				"CARAPACE_EDITOR":             bridge.ActionCarapaceBin().Split(),
				"CARAPACE_ENV":                _bool,
				"CARAPACE_HIDDEN": carapace.ActionStyledValuesDescribed(
					"0", "disabled", style.Carapace.KeywordNegative,
					"1", "enabled", style.Carapace.KeywordPositive,
					"2", "enabled including _carapace", style.Carapace.KeywordPositive,
				),
				"CARAPACE_LENIENT": _bool,
				"CARAPACE_LOG":     _bool,
				"CARAPACE_MATCH": carapace.ActionValuesDescribed(
					"0", "CASE_SENSITIVE",
					"1", "CASE_INSENSITIVE",
				).StyleF(style.ForKeyword),
				"CARAPACE_MERGEFLAGS": _bool,
				"CARAPACE_NOSPACE": carapace.ActionValuesDescribed(
					"*", "match all",
				).UniqueList(""),
				"CARAPACE_SANDBOX":    carapace.ActionValues(),
				"CARAPACE_TOOLTIP":    _bool,
				"CARAPACE_UNFILTERED": _bool,
				// carapace-bin
				"CARAPACE_EXCLUDES": carapace.ActionCallback(func(c carapace.Context) carapace.Action {
					c.Setenv(env.CARAPACE_EXCLUDES, "")
					return carapacebin.ActionCompleters(false).Invoke(c).ToA() // TODO prevent/handle variants,groups?
				}).UniqueList(","),
				"CARAPACE_BRIDGES": carapace.ActionStyledValues(
					"bash", "#d35673",
					"fish", "#7ea8fc",
					"inshellisense", style.Default,
					"zsh", "#efda53",
				).UniqueList(","),
				"CARAPACE_BUILTINS": carapace.ActionStyledValues(
					"bash", "#d35673",
					"bash-ble", "#c0039a",
					"cmd", "#4ed6d6",
					"cmd-clink", "#2b3436",
					"elvish", "#ffd6c9",
					"fish", "#7ea8fc",
					"nushell", "#29d866",
					"oil", "#373a36",
					"powershell", "#e8a16f",
					"tcsh", "#412f09",
					"xonsh", "#a8ffa9",
					"zsh", "#efda53",
				).UniqueList(","),
				"CARAPACE_STATE": carapace.ActionValuesDescribed(
					"0", "disabled",
					"1", "enabled (default items)",
					"aliases", "aliases",
					"all", "all supported items",
					"builtins", "builtins",
					"functions", "functions",
					"hashdirs", "named directories",
					"jobs", "jobs",
					"variables", "variables",
				).UniqueList(","),
				"CARAPACE_ZSH_STYLE_LIMIT": carapace.ActionValues(),
			},
		}
	}

}
