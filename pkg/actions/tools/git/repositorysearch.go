package git

import (
	"slices"
	"strings"

	"github.com/carapace-sh/carapace"
)

// RepositorySearchHostOpts defines a repository host of
// ActionRepositorySearch.
type RepositorySearchHostOpts struct {
	// Action completes OWNER/NAME of the host. It receives the value
	// including the host but without scheme and returns candidates
	// relative to it.
	Action func(c carapace.Context) carapace.InvokedAction

	// DefaultOrg optionally derives a default owner which is suggested
	// when nothing is typed after the host.
	DefaultOrg func(host string) string

	// AdditionalHosts optionally returns further hosts served by the
	// same Action, e.g. declared through an environment variable.
	AdditionalHosts func() []string
}

var (
	repositorySearchHostList []string
	repositorySearchHosts    = map[string]RepositorySearchHostOpts{}
)

// RegisterRepositorySearchHost registers an action completing
// OWNER/NAME for a repository host.
func RegisterRepositorySearchHost(host string, opts RepositorySearchHostOpts) {
	if _, ok := repositorySearchHosts[host]; !ok {
		repositorySearchHostList = append(repositorySearchHostList, host)
	}
	repositorySearchHosts[host] = opts
}

// SearchOpts controls ActionRepositorySearch.
type SearchOpts struct {
	Prefix bool
	// Hosts restricts completion to these hosts; empty completes all
	// registered hosts.
	Hosts []string
}

func (o SearchOpts) Default() SearchOpts {
	o.Prefix = true
	return o
}

// ActionRepositorySearch completes repositories of registered hosts
//
//	https://github.com/spf13/cobra
//	https://gitlab.com/gitlab-org/gitlab-runner
//	https://tangled.org/tangled.org/core
func ActionRepositorySearch(opts SearchOpts) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		prefix := ""
		if opts.Prefix {
			prefix = "https://"
			if !strings.HasPrefix(c.Value, prefix) {
				return carapace.ActionValues(prefix).NoSpace()
			}
			c.Value = strings.TrimPrefix(c.Value, prefix)
		}

		hosts := make([]string, 0)
		for _, host := range repositorySearchHostList {
			entry := repositorySearchHosts[host]
			if len(opts.Hosts) > 0 && !slices.Contains(opts.Hosts, host) {
				continue
			}
			hosts = append(hosts, host)
			if entry.AdditionalHosts != nil {
				for _, additional := range entry.AdditionalHosts() {
					if !slices.Contains(hosts, additional) {
						hosts = append(hosts, additional)
					}
				}
			}
		}

		if !strings.Contains(c.Value, "/") {
			return carapace.ActionValues(hosts...).Invoke(c).Prefix(prefix).Suffix("/").ToA().NoSpace()
		}

		splitted := strings.Split(c.Value, "/")
		for _, host := range repositorySearchHostList {
			entry := repositorySearchHosts[host]
			if entry.Action == nil {
				continue
			}
			related := []string{host}
			if entry.AdditionalHosts != nil {
				related = append(related, entry.AdditionalHosts()...)
			}
			if !slices.Contains(related, splitted[0]) {
				continue
			}
			rest := strings.TrimPrefix(c.Value, splitted[0]+"/")
			if rest == "" && entry.DefaultOrg != nil {
				c.Value = splitted[0] + "/" + entry.DefaultOrg(splitted[0])
			}
			return entry.Action(c).Prefix(prefix).ToA()
		}
		return carapace.ActionValues()
	})
}
