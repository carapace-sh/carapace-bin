package tangled

import (
	"fmt"
	"net/url"

	"github.com/carapace-sh/carapace/pkg/traverse"
	"github.com/carapace-sh/carapace/pkg/uid"
)

func Uid(host string, opts ...string) func(s string, uc uid.Context) (*url.URL, error) {
	return func(s string, uc uid.Context) (*url.URL, error) {
		if length := len(opts); length%2 != 0 {
			return nil, fmt.Errorf("invalid amount of arguments [tangled.Uid]: %v", length)
		}

		uid := &url.URL{
			Scheme: "tangled",
			Host:   host,
			Path:   s,
		}
		values := uid.Query()
		if repo, ok := uc.LookupEnv("TANGLED_REPO"); ok {
			values.Add("TANGLED_REPO", repo)
		}
		if user, ok := uc.LookupEnv("TANGLED_USER"); ok {
			values.Add("TANGLED_USER", user)
		}
		if workTree, err := traverse.GitWorkTree(uc); err == nil {
			values.Add("worktree", workTree)
		} else if dir, err := traverse.Parent(".jj")(uc); err == nil {
			values.Add("worktree", dir) // jj checkouts may not have a .git dir
		}
		for i := 0; i < len(opts); i += 2 {
			if opts[i+1] != "" { // implicitly skip empty values
				values.Add(opts[i], opts[i+1])
			}
		}
		uid.RawQuery = values.Encode()

		return uid, nil
	}
}
