package tangled

import (
	"encoding/json"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/styles"
)

type ticketItem struct {
	State string `json:"state"`
	URI   string `json:"uri"`
	Value struct {
		Title struct {
			Text string `json:"text"`
		} `json:"title"`
	} `json:"value"`
}

func actionTickets(host, command string) carapace.Action {
	return carapace.ActionExecCommand("tangled", "--quiet", command, "list", "--template", "json", "--limit", "1000")(func(output []byte) carapace.Action {
		var items []ticketItem
		if err := json.Unmarshal(output, &items); err != nil {
			return carapace.ActionMessage("failed to parse tickets: " + err.Error())
		}
		vals := make([]string, 0)
		for _, item := range items {
			vals = append(vals, rkey(item.URI), trimmed(item.Value.Title.Text), styles.Tangled.ForState(item.State, carapace.Context{}))
		}
		return carapace.ActionStyledValuesDescribed(vals...)
	}).Tag("tickets").UidF(Uid(host)).QueryF(Uid(host))
}

// ActionIssues completes issue numbers
//
//	4976 (Changing "forked from")
//	4974 (another issue)
func ActionIssues() carapace.Action {
	return actionTickets("issue", "issue").Tag("issues")
}

// ActionPulls completes pull request numbers
//
//	4978 (Show Dolly with a white outline)
//	4960 (another pull request)
func ActionPulls() carapace.Action {
	return actionTickets("pull", "pull").Tag("pull requests")
}

// ActionTickets completes issue and pull request numbers
//
//	4976 (Changing "forked from")
//	4978 (Show Dolly with a white outline)
func ActionTickets() carapace.Action {
	return carapace.Batch(ActionIssues(), ActionPulls()).ToA().Tag("tickets").UidF(Uid("ticket")).QueryF(Uid("ticket"))
}
