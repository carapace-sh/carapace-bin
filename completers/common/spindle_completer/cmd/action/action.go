package action

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var columnSplit = regexp.MustCompile(`\s{3,}`)

// ActionExecutors completes registered executors
//
//	build-1 (expires never)
//	gpu-1 (expires 2026-12-31T00:00:00Z)
func ActionExecutors(cmd *cobra.Command) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionExecCommand("spindle", "mill", "executor", "list", "--db", cmd.Flag("db").Value.String())(func(output []byte) carapace.Action {
			vals := make([]string, 0)
			lines := strings.Split(string(output), "\n")
			for _, line := range lines[1:] {
				cols := columnSplit.Split(strings.TrimSpace(line), -1)
				if len(cols) < 2 || cols[0] == "NAME" {
					continue
				}
				vals = append(vals, cols[0], fmt.Sprintf("expires %s", cols[2]))
			}
			return carapace.ActionValuesDescribed(vals...)
		})
	}).Tag("executors")
}

// ActionExecutorLabels completes labels assigned to registered executors
//
//	build
//	gpu
func ActionExecutorLabels(cmd *cobra.Command) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionExecCommand("spindle", "mill", "executor", "list", "--db", cmd.Flag("db").Value.String())(func(output []byte) carapace.Action {
			labels := make(map[string]bool)
			lines := strings.Split(string(output), "\n")
			for _, line := range lines[1:] {
				cols := columnSplit.Split(strings.TrimSpace(line), -1)
				if len(cols) < 4 || cols[0] == "NAME" {
					continue
				}
				for _, label := range strings.Split(cols[3], ",") {
					labels[label] = true
				}
			}
			vals := make([]string, 0, len(labels))
			for label := range labels {
				vals = append(vals, label)
			}
			sort.Strings(vals)
			return carapace.ActionValues(vals...)
		})
	}).Tag("labels")
}

// ActionDids completes DIDs known to this spindle
//
//	did:plc:z72i7hdynmk6r22z27h6tvur (user)
//	did:plc:abcdefghijklmnopqrstuvwxyz012345 (repo)
func ActionDids(cmd *cobra.Command) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionExecCommand("spindle", "quota", "usage", "--db", cmd.Flag("db").Value.String())(func(output []byte) carapace.Action {
			scopes := make(map[string]string)
			lines := strings.Split(string(output), "\n")
			for _, line := range lines[1:] {
				cols := columnSplit.Split(strings.TrimSpace(line), -1)
				if len(cols) < 3 || cols[0] == "SCOPE" {
					continue
				}
				scopes[cols[1]] = cols[0]
			}
			vals := make([]string, 0, len(scopes)*2)
			dids := make([]string, 0, len(scopes))
			for did := range scopes {
				dids = append(dids, did)
			}
			sort.Strings(dids)
			for _, did := range dids {
				vals = append(vals, did, scopes[did])
			}
			return carapace.ActionValuesDescribed(vals...)
		})
	}).Tag("dids")
}
