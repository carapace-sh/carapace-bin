package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/agy"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "agy",
	Short: "Google Antigravity AI Agent command-line interface",
	Long:  "https://antigravity.google/docs/cli",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddGroup(&cobra.Group{ID: "engine", Title: "Engine"})
	rootCmd.AddGroup(&cobra.Group{ID: "integration", Title: "Integration"})
	rootCmd.AddGroup(&cobra.Group{ID: "configuration", Title: "Configuration"})

	carapace.Gen(rootCmd).Standalone()
	rootCmd.Flags().StringArray("add-dir", []string{}, "Add a directory to the workspace (repeatable)")
	rootCmd.Flags().String("agent", "", "Agent for the current CLI session")
	rootCmd.Flags().BoolP("continue", "c", false, "Continue the most recent conversation")
	rootCmd.Flags().StringP("conversation", "r", "", "Resume a previous conversation by ID")
	rootCmd.Flags().Bool("dangerously-skip-permissions", false, "Auto-approve all tool permission requests without prompting")
	rootCmd.Flags().Bool("disable-slash-commands", false, "Disable slash command and skill expansion in print mode")
	rootCmd.Flags().String("effort", "", "Reasoning effort for the current CLI session (none|low|medium|high|xhigh|max)")
	rootCmd.Flags().Bool("hub", false, "Serve the Web UI on a local port instead of the terminal UI")
	rootCmd.Flags().String("hub-port", "0", "Port for the web UI in --hub mode; 0 uses 4400")
	rootCmd.Flags().String("input-format", "text", "Input format for print mode (text, stream-json)")
	rootCmd.Flags().String("json-schema", "", "Optional JSON schema string or path to a schema file to enforce structured output")
	rootCmd.Flags().String("log-file", "", "Override CLI log file path")
	rootCmd.Flags().String("mode", "", "Set the agent execution mode for this session (accept-edits, auto, plan)")
	rootCmd.Flags().String("model", "", "Model for the current CLI session")
	rootCmd.Flags().Bool("new-project", false, "Create a new project for this session")
	rootCmd.Flags().Bool("no-server", false, "Run with an embedded language server instead of attaching to or starting a shared server")
	rootCmd.Flags().String("output-format", "text", "Output format for print mode (text, json, stream-json)")
	rootCmd.Flags().StringP("print", "p", "", "Run a single prompt non-interactively and print the response")
	rootCmd.Flags().String("print-timeout", "0s", "Optional time limit for print mode; 0 waits until the turn completes")
	rootCmd.Flags().String("project", "", "Project ID or project name for the current CLI session")
	rootCmd.Flags().String("prompt", "", "Alias for --print")
	rootCmd.Flags().StringP("prompt-interactive", "i", "", "Run an initial prompt interactively and continue the session")
	rootCmd.Flags().Bool("remote-agent", false, "Run this session's conversations using remote agents")
	rootCmd.Flags().Bool("remote-control", false, "Create a remote connection for the CLI session on start up")
	rootCmd.Flags().String("resume", "", "Alias for --conversation")
	rootCmd.Flags().Bool("sandbox", false, "Run in a sandbox with terminal restrictions enabled")
	rootCmd.Flags().Bool("server", false, "Attach to a running shared CLI server (fail if none is running)")
	rootCmd.Flags().String("settings", "", "Settings for this session only, never saved: a JSON object of settings.json keys, inline or as a file path")
	rootCmd.Flags().Bool("version", false, "Show version")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"add-dir":       carapace.ActionDirectories(),
		"agent":         agy.ActionAgents(),
		"conversation":  agy.ActionConversations(),
		"effort":        carapace.ActionValues("none", "low", "medium", "high", "xhigh", "max"),
		"input-format":  carapace.ActionValues("stream-json", "text"),
		"json-schema":   carapace.ActionFiles(".json"),
		"log-file":      carapace.ActionFiles(),
		"mode":          carapace.ActionValues("accept-edits", "auto", "plan"),
		"model":         agy.ActionModels(),
		"output-format": carapace.ActionValues("json", "stream-json", "text"),
		"print-timeout": carapace.ActionValues("1h", "1m", "10m", "30s").Usage("duration (e.g., 5m, 1h30m)"),
		"resume":        agy.ActionConversations(),
		"settings":      carapace.ActionFiles(".json"),
	})
}
