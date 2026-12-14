package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var help_workspaceCmd = &cobra.Command{
	Use:   "workspace",
	Short: "Inspect or manage server-tracked workspace states on the server",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(help_workspaceCmd).Standalone()

	helpCmd.AddCommand(help_workspaceCmd)
}
