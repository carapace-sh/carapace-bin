package env

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/carapace-sh/carapace/pkg/condition"
	"github.com/carapace-sh/carapace/pkg/style"
)

func init() {
	knownVariables["tangled"] = func() variables {
		return variables{
			Condition: condition.Executable("tangled"),
			Variables: map[string]string{
				"TANGLED":                 "Path to the tangled executable, set for plugin commands",
				"TANGLED_APPVIEW":         "The appview to read from",
				"TANGLED_CACHE_DIR":       "The directory where cached data is stored",
				"TANGLED_CONFIG":          "Path to the user config file, instead of config.toml in TANGLED_CONFIG_DIR",
				"TANGLED_CONFIG_DIR":      "The directory where the user config file is stored",
				"TANGLED_CONFIG_FILES":    "Additional TOML config files to read, after the user config",
				"TANGLED_CONFIG_ITEMS":    "Config overrides as NAME=VALUE, one per line",
				"TANGLED_DIFF_PAGER":      "The pager used for diffs",
				"TANGLED_EDITOR":          "The editor used to compose titles and bodies",
				"TANGLED_HOSTS":           "Additional hosts to check for a tangled checkout (comma-separated)",
				"TANGLED_HTTP_TIMEOUT":    "Seconds to wait for HTTP requests before giving up",
				"TANGLED_HANDLE_TTL":      "Seconds to cache handle resolution before refreshing",
				"TANGLED_INPUT_*":         "Workflow input for CI pipelines, exposed to workflow steps",
				"TANGLED_INTERACTIVE":     "When to open the editor interactively: auto, always or never",
				"TANGLED_JETSTREAM":       "Jetstream to listen to for events",
				"TANGLED_KNOT_URL":        "Send knot writes here instead of to the repository's knot",
				"TANGLED_LOG":             "Log filter, such as error, info or trace",
				"TANGLED_OAUTH_CLIENT_ID": "OAuth client ID to log in with, or `loopback` for a development client",
				"TANGLED_PAGER":           "The pager used for long output",
				"TANGLED_PASSWORD":        "Log in with the account's password instead of OAuth",
				"TANGLED_PLC_URL":         "PLC directory used to verify OAuth logins",
				"TANGLED_QUIET":           "Silence status messages and hints",
				"TANGLED_REPO":            "Repository to work with: OWNER/NAME, a Tangled URL or a DID",
				"TANGLED_SPINDLE_URL":     "Send pipeline and secret calls here instead of to the repository's spindle",
				"TANGLED_STATE_DIR":       "The directory where logins are stored",
				"TANGLED_TEMPLATE":        "Which output template list and view commands render with",
				"TANGLED_USER":            "Account to act as: the handle or DID of an account you've logged in with",
				"TANGLED_WEB":             "The base URL used for printed web links",
			},
			VariableCompletion: map[string]carapace.Action{
				"TANGLED_APPVIEW":     carapace.ActionValues("https://api.tangled.org"),
				"TANGLED_CACHE_DIR":   carapace.ActionDirectories(),
				"TANGLED_CONFIG":      carapace.ActionFiles(),
				"TANGLED_CONFIG_DIR":  carapace.ActionDirectories(),
				"TANGLED_INTERACTIVE": carapace.ActionValues("always", "auto", "never").StyleF(style.ForKeyword),
				"TANGLED_JETSTREAM":   carapace.ActionValues("wss://index.tangled.network/subscribe"),
				"TANGLED_LOG":         carapace.ActionValues("debug", "error", "info", "trace", "warn").StyleF(style.ForLogLevel),
				"TANGLED_PLC_URL":     carapace.ActionValues("https://plc.directory"),
				"TANGLED_QUIET":       carapace.ActionValues("false", "true").StyleF(style.ForKeyword),
				"TANGLED_REPO":        tangled.ActionRepos(),
				"TANGLED_STATE_DIR":   carapace.ActionDirectories(),
				"TANGLED_TEMPLATE":    tangled.ActionTemplates(),
				"TANGLED_USER":        tangled.ActionAccounts(),
				"TANGLED_WEB":         carapace.ActionValues("https://tangled.org"),
			},
		}
	}
}
