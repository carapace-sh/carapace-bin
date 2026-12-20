package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var invite_helpCmd = &cobra.Command{
	Use:     "help",
	Short:   "Shows a list of commands or help for one command",
	Aliases: []string{"h"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(invite_helpCmd).Standalone()

	inviteCmd.AddCommand(invite_helpCmd)
}
