package action

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	"github.com/spf13/cobra"
)

func init() {
	git.RegisterRepositorySearchHost("gitlab.com", git.RepositorySearchHostOpts{
		Action: func(c carapace.Context) carapace.InvokedAction {
			return ActionRepo(&cobra.Command{}).Invoke(c) // TODO supports hosts
		},
	})
}
