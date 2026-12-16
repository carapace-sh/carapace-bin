package tangled

import (
	"encoding/json"

	"github.com/carapace-sh/carapace"
)

type artifactItem struct {
	URI   string `json:"uri"`
	Value struct {
		Name string `json:"name"`
	} `json:"value"`
}

// ActionArtifacts completes artifact IDs
//
//	3lp55kppivv2v (test)
//	3lzcv26z2wqeh (release)
func ActionArtifacts() carapace.Action {
	return carapace.ActionExecCommand("tangled", "--quiet", "artifact", "list", "--template", "json", "--limit", "1000")(func(output []byte) carapace.Action {
		var items []artifactItem
		if err := json.Unmarshal(output, &items); err != nil {
			return carapace.ActionMessage("failed to parse artifacts: " + err.Error())
		}
		vals := make([]string, 0)
		for _, item := range items {
			vals = append(vals, rkey(item.URI), trimmed(item.Value.Name))
		}
		return carapace.ActionValuesDescribed(vals...)
	}).Tag("artifacts").UidF(Uid("artifact")).QueryF(Uid("artifact"))
}
