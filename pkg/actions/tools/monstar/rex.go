package monstar

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/net"
)

// ActionRexTargets completes Rex server targets
// Targets are `local`, a tailnet `host[:port]` (port 7297 by default),
// `http://host[:port]`, or `unix://path`.
//
//	local (this machine's server)
//	xps (tailnet listener, port 7297 by default)
func ActionRexTargets() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		if rest, ok := strings.CutPrefix(c.Value, "unix://"); ok {
			c.Value = rest
			return carapace.ActionFiles().Invoke(c).Prefix("unix://").ToA()
		}
		if rest, ok := strings.CutPrefix(c.Value, "http://"); ok {
			c.Value = rest
			return net.ActionHosts().Invoke(c).Prefix("http://").ToA()
		}
		return carapace.Batch(
			carapace.ActionValuesDescribed("local", "this machine's server"),
			net.ActionHosts(),
		).ToA().Uid("monstar", "rex-target")
	})
}

// ActionRexBlocks completes block ids of running shells in the monstar
// session of a Rex server
// Requires the `rex` CLI and a reachable Rex server.
//
//	01a20d64-cc52-7054-973c-4555d07099a5
func ActionRexBlocks() carapace.Action {
	return carapace.ActionExecCommandE("rex", "api", "call", "-s", "monstar", "session.list_blocks")(func(output []byte, err error) carapace.Action {
		if err != nil {
			return carapace.ActionMessage(err.Error())
		}
		var message any
		if err := json.Unmarshal(output, &message); err != nil {
			return carapace.ActionMessage(err.Error())
		}
		ids := []string{}
		actionBlockIDs(message, &ids)
		sort.Strings(ids)
		return carapace.ActionValues(ids...).Tag("rex blocks").Uid("monstar", "rex-block")
	})
}

// actionBlockIDs collects block_id fields from nested JSON objects.
func actionBlockIDs(value any, ids *[]string) {
	switch value := value.(type) {
	case map[string]any:
		for key, item := range value {
			if key == "block_id" {
				if id, ok := item.(string); ok {
					*ids = append(*ids, id)
				}
			}
			actionBlockIDs(item, ids)
		}
	case []any:
		for _, item := range value {
			actionBlockIDs(item, ids)
		}
	}
}
