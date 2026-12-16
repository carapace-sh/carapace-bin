package tangled

import (
	"encoding/json"

	"github.com/carapace-sh/carapace"
)

type secretItem struct {
	Key string `json:"key"`
}

// ActionSecrets completes secret keys
//
//	DEPLOY_TOKEN
//	SIGNING_KEY
func ActionSecrets() carapace.Action {
	return carapace.ActionExecCommand("tangled", "--quiet", "secret", "list", "--template", "json")(func(output []byte) carapace.Action {
		var items []secretItem
		if err := json.Unmarshal(output, &items); err != nil {
			return carapace.ActionMessage("failed to parse secrets: " + err.Error())
		}
		vals := make([]string, 0)
		for _, item := range items {
			vals = append(vals, item.Key)
		}
		return carapace.ActionValues(vals...)
	}).Tag("secrets").UidF(Uid("secret")).QueryF(Uid("secret"))
}
