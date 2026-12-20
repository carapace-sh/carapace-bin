package tangled

import (
	"encoding/json"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/styles"
	"github.com/carapace-sh/carapace/pkg/style"
)

type login struct {
	Current bool   `json:"current"`
	Handle  string `json:"handle"`
	DID     string `json:"did"`
	Valid   bool   `json:"valid"`
}

// ActionAccounts completes logged in accounts
//
//	alice.tngl.sh (did:plc:z72i7hdynmk6r22z27h6tvur)
func ActionAccounts() carapace.Action {
	return actionLogins(func(logins []login) carapace.Action {
		vals := make([]string, 0)
		for _, l := range logins {
			s := accountStyle(l)
			vals = append(vals, l.Handle, l.DID, s)
		}
		return carapace.ActionStyledValuesDescribed(vals...)
	}).Tag("accounts").UidF(Uid("account"))
}

// ActionAccountDids completes DIDs of logged in accounts
//
//	did:plc:z72i7hdynmk6r22z27h6tvur (alice.tngl.sh)
func ActionAccountDids() carapace.Action {
	return actionLogins(func(logins []login) carapace.Action {
		vals := make([]string, 0)
		for _, l := range logins {
			s := accountStyle(l)
			vals = append(vals, l.DID, l.Handle, s)
		}
		return carapace.ActionStyledValuesDescribed(vals...)
	}).Tag("accounts").UidF(Uid("account"))
}

func actionLogins(callback func([]login) carapace.Action) carapace.Action {
	return carapace.ActionExecCommand("tangled", "auth", "status", "--template", "json")(func(output []byte) carapace.Action {
		var logins []login
		if err := json.Unmarshal(output, &logins); err != nil {
			return carapace.ActionMessage("failed to parse accounts: " + err.Error())
		}
		return callback(logins)
	})
}

func accountStyle(l login) (s string) {
	s = style.Default
	switch {
	case !l.Valid:
		s = styles.Tangled.AccountInvalid
	case l.Current:
		s = styles.Tangled.AccountCurrent
	}
	return
}
