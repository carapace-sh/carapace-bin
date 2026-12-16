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
				"TANGLED_APPVIEW":         "The appview to read from",
				"TANGLED_HOSTS":           "Additional hosts to check for a tangled checkout (comma-separated)",
				"TANGLED_INPUT_*":         "Workflow input for CI pipelines, exposed to workflow steps",
				"TANGLED_JETSTREAM":       "Jetstream to listen to for events",
				"TANGLED_KNOT_URL":        "Send knot writes here instead of to the repository's knot",
				"TANGLED_LOG":             "Log filter, such as error, info or trace",
				"TANGLED_OAUTH_CLIENT_ID": "OAuth client ID to log in with, or `loopback` for a development client",
				"TANGLED_PASSWORD":        "Log in with the account's password instead of OAuth",
				"TANGLED_PLC_URL":         "PLC directory used to verify OAuth logins",
				"TANGLED_QUIET":           "Silence status messages and hints",
				"TANGLED_REPO":            "Repository to work with: OWNER/NAME, a Tangled URL or a DID",
				"TANGLED_SPINDLE_URL":     "Send pipeline and secret calls here instead of to the repository's spindle",
				"TANGLED_STATE_DIR":       "The directory where logins are stored",
				"TANGLED_USER":            "Account to act as: the handle or DID of an account you've logged in with",
				"TANGLED_WEB":             "The base URL used for printed web links",
			},
			VariableCompletion: map[string]carapace.Action{
				"TANGLED_APPVIEW":   carapace.ActionValues("https://api.tangled.org"),
				"TANGLED_JETSTREAM": carapace.ActionValues("wss://index.tangled.network/subscribe"),
				"TANGLED_LOG":       carapace.ActionValues("debug", "error", "info", "trace", "warn").StyleF(style.ForLogLevel),
				"TANGLED_PLC_URL":   carapace.ActionValues("https://plc.directory"),
				"TANGLED_QUIET":     carapace.ActionValues("false", "true").StyleF(style.ForKeyword),
				"TANGLED_REPO":      tangled.ActionRepos(),
				"TANGLED_STATE_DIR": carapace.ActionDirectories(),
				"TANGLED_USER":      tangled.ActionAccounts(),
				"TANGLED_WEB":       carapace.ActionValues("https://tangled.org"),
			},
		}
	}
}
