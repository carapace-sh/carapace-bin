package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bridge/pkg/actions/bridge"
	"github.com/spf13/cobra"
)

var bakeCmd = &cobra.Command{
	Use:                "bake [OPTIONS] [TARGET...]",
	Short:              "Build from a file",
	Run:                func(cmd *cobra.Command, args []string) {},
	GroupID:            "common",
	DisableFlagParsing: true,
}

func init() {
	carapace.Gen(bakeCmd).Standalone()

	rootCmd.AddCommand(bakeCmd)

	carapace.Gen(bakeCmd).PositionalAnyCompletion(
		bridge.ActionCarapaceBin("docker-buildx", "bake"),
	)
}
