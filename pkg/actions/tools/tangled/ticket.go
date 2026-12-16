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

type TicketOpts struct {
	// state filters tickets
	Closed bool
	Open   bool
}

func (o TicketOpts) Default() TicketOpts {
	o.Closed = true
	o.Open = true
	return o
}

func (o TicketOpts) state() string {
	switch {
	case o.Open && o.Closed:
		return "all"
	case o.Open:
		return "open"
	default:
		return "closed"
	}
}

func actionTickets(host, command string, opts TicketOpts) carapace.Action {
	if !opts.Open && !opts.Closed {
		return carapace.ActionValues()
	}
	return carapace.ActionExecCommand("tangled", "--quiet", command, "list", "--template", "json", "--order", "newest", "--state", opts.state(), "--limit", "1000")(func(output []byte) carapace.Action {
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
func ActionIssues(opts TicketOpts) carapace.Action {
	return actionTickets("issue", "issue", opts).Tag("issues")
}

// ActionPulls completes pull request numbers
//
//	4978 (Show Dolly with a white outline)
//	4960 (another pull request)
func ActionPulls(opts TicketOpts) carapace.Action {
	return actionTickets("pull", "pull", opts).Tag("pull requests")
}

// ActionTickets completes issue and pull request numbers
//
//	4976 (Changing "forked from")
//	4978 (Show Dolly with a white outline)
func ActionTickets(opts TicketOpts) carapace.Action {
	return carapace.Batch(ActionIssues(opts), ActionPulls(opts)).ToA().Tag("tickets").UidF(Uid("ticket")).QueryF(Uid("ticket"))
}
