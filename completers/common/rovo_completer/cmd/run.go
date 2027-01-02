package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/completers/common/rovo_completer/cmd/action"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Start a session or run a single instruction",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(runCmd).Standalone()

	runCmd.Flags().String("config-file", "", "Use a custom configuration file")
	runCmd.Flags().Bool("help", false, "Show command help")
	runCmd.Flags().String("restore", "", "Resume a session by ID or use the latest session")
	runCmd.Flags().Bool("web", false, "Open the web interface")
	runCmd.Flags().String("worktree", "", "Use a Git worktree with an optional name")
	runCmd.Flags().Bool("yolo", false, "Run in YOLO mode, without asking permission for tool use")

	runCmd.Flag("help").Hidden = true
	runCmd.Flag("restore").NoOptDefVal = " "
	runCmd.Flag("worktree").NoOptDefVal = " "
	rootCmd.AddCommand(runCmd)

	carapace.Gen(runCmd).FlagCompletion(carapace.ActionMap{
		"config-file": carapace.ActionFiles(),
		"restore":     action.ActionSessions(),
		"worktree":    action.ActionWorktrees(),
	})
}
