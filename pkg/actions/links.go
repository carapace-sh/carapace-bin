// package actions wires actions of subpackages that cannot reference each
// other directly due to import cycles. It is imported by the main carapace
// binary so the init registration applies wherever it is linked.
package actions

import (
	"os"
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
)

func init() {
	// tangled can't register itself: pkg/actions/tools/tangled/branch.go
	// depends on git.ActionLsRemoteRefs, so an import of the git package
	// from tangled would cycle.
	//
	// TANGLED_HOSTS declares additional knot hosts served by the same
	// action, defaulting to the corresponding org as owner.
	git.RegisterRepositorySearchHost("tangled.org", git.RepositorySearchHostOpts{
		Action: func(c carapace.Context) carapace.InvokedAction {
			host, rest, _ := strings.Cut(c.Value, "/")
			c.Value = rest
			return tangled.ActionRepos().Invoke(c).Prefix(host + "/")
		},
		DefaultOrg: func(host string) string {
			return strings.TrimPrefix(host, "knot.")
		},
		AdditionalHosts: func() []string {
			hosts := make([]string, 0)
			for _, knot := range strings.Split(os.Getenv("TANGLED_HOSTS"), ",") {
				if knot = strings.TrimSpace(knot); knot != "" {
					hosts = append(hosts, knot)
				}
			}
			return hosts
		},
	})
}
