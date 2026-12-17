package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/agy"
	"github.com/spf13/cobra"
)

var acpCmd = &cobra.Command{
	Use:     "acp",
	GroupID: "integration",
	Short:   "Start the Agent Client Protocol (ACP) stdio server",
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(acpCmd).Standalone()

	acpCmd.Flags().StringArray("add-dir", []string{}, "Add a directory to the workspace (repeatable)")
	acpCmd.Flags().String("agent", "", "Agent for the ACP session")
	acpCmd.Flags().String("app-data-dir", "antigravity-cli", "Path where application data is stored")
	acpCmd.Flags().Bool("dangerously-skip-permissions", false, "Auto-approve all tool permission requests")
	acpCmd.Flags().Bool("disable-telemetry", false, "If true, disable telemetry")
	acpCmd.Flags().String("gemini-dir", ".gemini", "Path where Gemini files are stored")
	acpCmd.Flags().String("ide-mcp-port", "0", "Port for host IDE tools MCP server (requires 'nc' in $PATH)")
	acpCmd.Flags().Bool("include-default-customizations", true, "Include default customizations")
	acpCmd.Flags().String("log-file", "", "Override ACP log file path")
	acpCmd.Flags().Bool("login", false, "Log in with Google interactively, then exit (ACP terminal auth)")
	acpCmd.Flags().Bool("process-per-session", false, "Serve each session from an isolated worker process")
	acpCmd.Flags().Bool("sandbox", false, "Run in a sandbox with terminal restrictions enabled")
	acpCmd.Flags().Bool("stdio", false, "Use stdio JSON-RPC transport (default)")

	rootCmd.AddCommand(acpCmd)

	carapace.Gen(acpCmd).FlagCompletion(carapace.ActionMap{
		"add-dir":      carapace.ActionDirectories(),
		"agent":        agy.ActionAgents(),
		"app-data-dir": carapace.ActionDirectories(),
		"gemini-dir":   carapace.ActionDirectories(),
		"log-file":     carapace.ActionFiles(),
	})
}
