package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bridge/pkg/actions/bridge"
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:                "server",
	Short:              "Manage JJ Server repositories and workspaces",
	DisableFlagParsing: true, // flags are handled by the bridged completer
	Hidden:             true, // revealed by the root completion when `jj server` is supported
	Run:                func(cmd *cobra.Command, args []string) {},
}

// supportsServer detects whether the `jj` binary provides the `server` subcommand.
func supportsServer(c carapace.Context) bool {
	return c.Command("jj", "server", "--help").Run() == nil
}

func init() {
	carapace.Gen(serverCmd).Standalone()

	rootCmd.AddCommand(serverCmd)

	carapace.Gen(serverCmd).PositionalAnyCompletion(
		bridge.ActionCarapaceBin("jj-server-cli"),
	)
}
