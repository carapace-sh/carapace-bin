package tangled

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/cache/key"
)

type labelDefinition struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type labelDefinitionItem struct {
	Value labelDefinition `json:"value"`
}

type labelDefinitionsResult struct {
	Items []labelDefinitionItem `json:"items"`
}

type repoRecord struct {
	URI string `json:"uri"`
}

// ActionLabels completes label definitions of the current repository
//
//	enhancement (#06B6D4)
//	wontfix (#64748B)
func ActionLabels() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		repo := c.Getenv("TANGLED_REPO")
		if repo == "" {
			if remotes := remoteRepos(c); len(remotes) > 0 {
				repo = remotes[0].Repository
			}
		}
		if repo == "" {
			return carapace.ActionMessage("no repository: pass --repo or work in a checkout")
		}

		return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			subject := repo
			if !strings.HasPrefix(repo, "did:") {
				owner, name, _ := strings.Cut(repo, "/")
				ownerDid := owner
				if !strings.HasPrefix(owner, "did:") {
					output, err := appviewXRPC(c, "org.tangled.actor.searchActorsTypeahead", map[string]string{"q": owner, "limit": "100"})
					if err != nil {
						return carapace.ActionMessage(err.Error())
					}
					var actors actorsResult
					if err := json.Unmarshal(output, &actors); err != nil {
						return carapace.ActionMessage("failed to parse actors: " + err.Error())
					}
					for _, actor := range actors.Actors {
						if actor.Handle == owner {
							ownerDid = actor.Did
							break
						}
					}
					if !strings.HasPrefix(ownerDid, "did:") {
						return carapace.ActionMessage("unknown account: " + owner)
					}
				}
				output, err := appviewXRPC(c, "org.tangled.repo.getRepoByName", map[string]string{"owner": ownerDid, "name": name})
				if err != nil {
					return carapace.ActionMessage(err.Error())
				}
				var record repoRecord
				if err := json.Unmarshal(output, &record); err != nil {
					return carapace.ActionMessage("failed to parse repository: " + err.Error())
				}
				if record.URI == "" {
					return carapace.ActionMessage("no such repository: " + repo)
				}
				subject = didOfURI(record.URI)
			}
			output, err := appviewXRPC(c, "org.tangled.label.listDefinitions", map[string]string{"subject": subject, "limit": "1000"})
			if err != nil {
				return carapace.ActionMessage(err.Error())
			}
			var result labelDefinitionsResult
			if err := json.Unmarshal(output, &result); err != nil {
				return carapace.ActionMessage("failed to parse labels: " + err.Error())
			}
			vals := make([]string, 0)
			for _, item := range result.Items {
				if item.Value.Name != "" {
					vals = append(vals, item.Value.Name, item.Value.Color)
				}
			}
			return carapace.ActionStyledValues(vals...)
		}).Cache(24*time.Hour, key.String(repo))
	}).Tag("labels")
}

// didOfURI returns the DID of an AT URI.
func didOfURI(uri string) string {
	trimmed := strings.TrimPrefix(uri, "at://")
	did, _, _ := strings.Cut(trimmed, "/")
	return did
}
