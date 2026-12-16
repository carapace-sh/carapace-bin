package tangled

import (
	"encoding/json"
	"os/exec"
	"strings"

	"github.com/carapace-sh/carapace"
)

type workflow struct {
	ID string `json:"id"`
}

type pipelineItem struct {
	ID      string `json:"id"`
	Commit  string `json:"commit"`
	Trigger struct {
		Type string `json:"$type"`
	} `json:"trigger"`
	Workflows []workflow `json:"workflows"`
}

// ActionPipelines completes pipeline IDs
//
//	3n4qgwmjq6d22 (d22bad2 pullRequest)
//	3mzcmrxt3wqeh (f9a97b8 push)
func ActionPipelines() carapace.Action {
	return carapace.ActionExecCommand("tangled", "--quiet", "pipeline", "list", "--template", "json", "--limit", "1000")(func(output []byte) carapace.Action {
		var items []pipelineItem
		if err := json.Unmarshal(output, &items); err != nil {
			return carapace.ActionMessage("failed to parse pipelines: " + err.Error())
		}
		vals := make([]string, 0)
		for _, item := range items {
			commit := item.Commit
			if len(commit) > 7 {
				commit = commit[:7]
			}
			kind := item.Trigger.Type
			if index := strings.LastIndex(kind, "."); index != -1 {
				kind = kind[index+1:]
			}
			vals = append(vals, item.ID, commit+" "+kind)
		}
		return carapace.ActionValuesDescribed(vals...)
	}).Tag("pipelines").UidF(Uid("pipeline")).QueryF(Uid("pipeline"))
}

// ActionWorkflows completes workflow names of a pipeline
//
//	blog.yml (3n4qgwmjq6d22)
func ActionWorkflows() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		output, err := exec.Command("tangled", "--quiet", "pipeline", "list", "--template", "json", "--limit", "1000").Output()
		if err != nil {
			return carapace.ActionMessage("failed to list pipelines")
		}
		var items []pipelineItem
		if err := json.Unmarshal(output, &items); err != nil {
			return carapace.ActionMessage("failed to parse pipelines: " + err.Error())
		}
		ids := map[string]bool{}
		for _, item := range items {
			ids[item.ID] = true
		}
		typedID := ""
		for _, arg := range c.Args {
			if ids[arg] {
				typedID = arg
				break
			}
		}
		vals := make([]string, 0)
		seen := map[string]bool{}
		for _, item := range items {
			if typedID != "" && item.ID != typedID {
				continue
			}
			for _, w := range item.Workflows {
				if w.ID != "" && !seen[w.ID] {
					seen[w.ID] = true
					vals = append(vals, w.ID, item.ID)
				}
			}
		}
		return carapace.ActionValuesDescribed(vals...)
	}).Tag("workflows").UidF(Uid("workflow")).QueryF(Uid("workflow"))
}
