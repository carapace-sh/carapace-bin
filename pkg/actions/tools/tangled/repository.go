package tangled

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"time"

	"github.com/carapace-sh/carapace"
)

type actor struct {
	Did    string `json:"did"`
	Handle string `json:"handle"`
}

type actorsResult struct {
	Actors []actor `json:"actors"`
}

type repoItem struct {
	URI   string `json:"uri"`
	Value struct {
		Declaration struct {
			Name string `json:"name"`
		} `json:"declaration"`
		Description string `json:"description"`
	} `json:"value"`
}

type reposResult struct {
	Items []repoItem `json:"items"`
}

type repoRemote struct {
	Repository string
	Remote     string
}

// remoteRepos parses the tangled remotes of this checkout.
func remoteRepos() []repoRemote {
	output, err := exec.Command("git", "remote", "-v").Output()
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	repos := make([]repoRemote, 0)
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		remote, remoteURL := fields[0], fields[1]
		var name string
		switch {
		case strings.HasPrefix(remoteURL, "https://tangled.org/"):
			name = strings.TrimSuffix(strings.TrimPrefix(remoteURL, "https://tangled.org/"), ".git")
		case strings.HasPrefix(remoteURL, "git@tangled.org:"):
			name = strings.TrimSuffix(strings.TrimPrefix(remoteURL, "git@tangled.org:"), ".git")
		default:
			continue
		}
		if name != "" && !seen[name] {
			seen[name] = true
			repos = append(repos, repoRemote{Repository: name, Remote: remote})
		}
	}
	return repos
}

// appviewXRPC queries an appview XRPC endpoint without authentication.
// The appview is resolved by the tangled CLI so that config, environment
// and the typed --appview flag are all honored.
func appviewXRPC(c carapace.Context, nsid string, params map[string]string) ([]byte, error) {
	output, err := c.Command("tangled", "--quiet", "config", "get", "api.appview").Output()
	if err != nil {
		output = []byte("https://api.tangled.org")
	}
	values := url.Values{}
	for key, value := range params {
		values.Set(key, value)
	}
	request, err := http.NewRequest("GET", strings.TrimSuffix(strings.TrimSpace(string(output)), "/")+"/xrpc/"+nsid+"?"+values.Encode(), nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%v returned %v", nsid, response.Status)
	}
	return io.ReadAll(response.Body)
}

// ActionRepositories completes repositories of tangled remotes in this checkout
//
//	tangled.org/core (origin)
func ActionRepositories() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		vals := make([]string, 0)
		for _, repo := range remoteRepos() {
			vals = append(vals, repo.Repository, repo.Remote)
		}
		return carapace.ActionValuesDescribed(vals...)
	}).Tag("repositories").UidF(Uid("repository")).QueryF(Uid("repository"))
}

// ActionRepos completes repositories as OWNER/NAME
//
//	tangled.org/core (Monorepo for Tangled)
func ActionRepos() carapace.Action {
	return carapace.ActionMultiParts("/", func(c carapace.Context) carapace.Action {
		switch len(c.Parts) {
		case 0:
			return carapace.Batch(
				actionRepoOwners(),
				actionRepoOwnerSearch(c.Value),
			).Invoke(c).Merge().ToA().Suffix("/")
		default:
			return actionRepoNames(c.Parts[0])
		}
	}).Tag("repositories").UidF(Uid("repository")).QueryF(Uid("repository"))
}

// actionRepoOwners completes owners of tangled remotes in this checkout.
func actionRepoOwners() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		vals := make([]string, 0)
		seen := map[string]bool{}
		for _, repo := range remoteRepos() {
			if owner, _, found := strings.Cut(repo.Repository, "/"); found && !seen[owner] {
				seen[owner] = true
				vals = append(vals, owner, repo.Remote)
			}
		}
		return carapace.ActionValuesDescribed(vals...)
	})
}

// actionRepoOwnerSearch completes owner handles by searching the appview.
func actionRepoOwnerSearch(prefix string) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		if prefix == "" {
			return carapace.ActionValues()
		}
		output, err := appviewXRPC(c, "org.tangled.actor.searchActorsTypeahead", map[string]string{"q": prefix, "limit": "100"})
		if err != nil {
			return carapace.ActionMessage(err.Error())
		}
		var result actorsResult
		if err := json.Unmarshal(output, &result); err != nil {
			return carapace.ActionMessage("failed to parse actors: " + err.Error())
		}
		vals := make([]string, 0)
		for _, actor := range result.Actors {
			vals = append(vals, actor.Handle, actor.Did)
		}
		return carapace.ActionValuesDescribed(vals...)
	})
}

// actionRepoNames completes repository names of an owner, given as handle or DID.
func actionRepoNames(owner string) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		vals := make([]string, 0)
		seen := map[string]bool{}
		for _, repo := range remoteRepos() {
			if candidate, _, found := strings.Cut(repo.Repository, "/"); found && candidate == owner {
				if name, _, found := strings.Cut(repo.Repository, "/"); found && !seen[name] {
					seen[name] = true
					vals = append(vals, name, repo.Remote)
				}
			}
		}
		subject := owner
		if !strings.HasPrefix(owner, "did:") {
			output, err := appviewXRPC(c, "org.tangled.actor.searchActorsTypeahead", map[string]string{"q": owner, "limit": "100"})
			if err != nil {
				return carapace.ActionMessage(err.Error())
			}
			var actors actorsResult
			if err := json.Unmarshal(output, &actors); err != nil {
				return carapace.ActionMessage("failed to parse actors: " + err.Error())
			}
			subject = ""
			for _, actor := range actors.Actors {
				if actor.Handle == owner {
					subject = actor.Did
					break
				}
			}
			if subject == "" {
				return carapace.ActionMessage("unknown account: " + owner)
			}
		}
		output, err := appviewXRPC(c, "org.tangled.repo.listRepos", map[string]string{"subject": subject, "limit": "1000"})
		if err != nil {
			return carapace.ActionMessage(err.Error())
		}
		var repos reposResult
		if err := json.Unmarshal(output, &repos); err != nil {
			return carapace.ActionMessage("failed to parse repositories: " + err.Error())
		}
		for _, item := range repos.Items {
			if name := item.Value.Declaration.Name; name != "" && !seen[name] {
				seen[name] = true
				vals = append(vals, name, item.Value.Description)
			}
		}
		return carapace.ActionValuesDescribed(vals...)
	})
}
