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
	return carapace.ActionExecCommand("tangled", "auth", "status", "--template", "json")(func(output []byte) carapace.Action {
		var logins []login
		if err := json.Unmarshal(output, &logins); err != nil {
			return carapace.ActionMessage("failed to parse accounts: " + err.Error())
		}
		vals := make([]string, 0)
		for _, l := range logins {
			s := style.Default
			switch {
			case !l.Valid:
				s = styles.Tangled.AccountInvalid
			case l.Current:
				s = styles.Tangled.AccountCurrent
			}
			vals = append(vals, l.Handle, l.DID, s)
		}
		return carapace.ActionStyledValuesDescribed(vals...)
	}).Tag("accounts").UidF(Uid("account"))
}
