package tangled

import (
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
)

// branchesURL resolves the git URL of the repository to complete
// branches for: TANGLED_REPO when set, else the tangled remote of
// this checkout.
func branchesURL(c carapace.Context) string {
	if repo := c.Getenv("TANGLED_REPO"); repo != "" {
		switch {
		case strings.Contains(repo, "://"):
			return repo
		case strings.Contains(repo, "did:"):
			// a DID alone can't be mapped to a cloneable URL here
		default:
			if owner, name, found := strings.Cut(repo, "/"); found && owner != "" && name != "" {
				return webURL(c) + "/" + owner + "/" + name
			}
		}
	}
	if repos := remoteRepos(c); len(repos) > 0 {
		return repos[0].URL
	}
	return ""
}

// ActionBranches completes branches of the corresponding repository
//
//	master (3fbdef3c6a10094812a15cba8e825898b757dfb3)
func ActionBranches() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		url := branchesURL(c)
		if url == "" {
			return carapace.ActionMessage("no tangled remote found in this checkout")
		}
		return git.ActionLsRemoteRefs(git.LsRemoteRefOption{Url: url, Branches: true})
	}).Tag("branches").UidF(Uid("branch")).QueryF(Uid("branch"))
}
