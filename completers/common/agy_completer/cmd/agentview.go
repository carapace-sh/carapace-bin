package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var agentviewCmd = &cobra.Command{
	Use:     "agentview",
	GroupID: "engine",
	Short:   "Open the CLI on the Agent View: every conversation, what waits on you",
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(agentviewCmd).Standalone()

	agentviewCmd.Flags().Bool("needs-you", false, "Show only the conversations that wait on you")
	agentviewCmd.Flags().Bool("remote-agent", false, "Run this session's conversations using remote agents")

	rootCmd.AddCommand(agentviewCmd)
}
