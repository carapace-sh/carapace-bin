package gh

import (
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
)

func init() {
	// TrailerOwners is set here as ActionOwners depends on the gh
	// config which the git package can't import without a cycle.
	git.TrailerOwners = func() carapace.Action {
		return ActionOwners(HostOpts{})
	}

	git.RegisterRepositorySearchHost("github.com", git.RepositorySearchHostOpts{
		Action: func(c carapace.Context) carapace.InvokedAction {
			prefix, rest, _ := strings.Cut(c.Value, "/")
			c.Value = rest
			return ActionOwnerRepositories(HostOpts{}).Invoke(c).Prefix(prefix + "/")
		},
	})
}
