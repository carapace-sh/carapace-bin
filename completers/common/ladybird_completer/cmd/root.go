package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/completers/common/ladybird_completer/cmd/action"
	"github.com/carapace-sh/carapace-bin/pkg/actions/net"
	"github.com/carapace-sh/carapace-bin/pkg/actions/net/http"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ladybird",
	Short: "The Ladybird web browser :^)",
	Long:  "https://ladybird.org/",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}
func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().Bool("allow-popups", false, "Disable popup blocking by default")
	rootCmd.Flags().StringP("certificate", "C", "", "Path to a certificate file")
	rootCmd.Flags().BoolP("collect-garbage-on-every-allocation", "g", false, "Collect garbage after every JS heap allocation")
	rootCmd.Flags().StringArray("content-blocker-list", nil, "Path to a content blocker list. May be specified multiple times.")
	rootCmd.Flags().StringArray("debug-process", nil, "Wait for a debugger to attach to the given process name (ladybird-render, ladybird-net, etc.)")
	rootCmd.Flags().String("default-time-zone", "", "Default time zone")
	rootCmd.Flags().String("device-pixel-ratio", "", "Set the device pixel ratio (default: 1) (only supported for headless terminal mode)")
	rootCmd.Flags().String("devtools", "", "Enable the Firefox DevTools server, with an optional port")
	rootCmd.Flags().Bool("disable-content-blocker", false, "Disable content blocker")
	rootCmd.Flags().String("disable-features", "", "Turn off platform features, and the features that depend on them")
	rootCmd.Flags().Bool("disable-http-disk-cache", false, "Disable HTTP disk cache")
	rootCmd.Flags().Bool("disable-http-memory-cache", false, "Disable HTTP memory cache")
	rootCmd.Flags().Bool("disable-sandbox", false, "Disable helper process sandboxing")
	rootCmd.Flags().Bool("disable-scripting", false, "Disable scripting by default")
	rootCmd.Flags().Bool("disable-scrollbar-painting", false, "Don't paint horizontal or vertical scrollbars on the main viewport")
	rootCmd.Flags().Bool("disable-sql-database", false, "Disable SQL database")
	rootCmd.Flags().String("dns-port", "", "Set the DNS server port (default: 53 or 853 if --dot)")
	rootCmd.Flags().String("dns-server", "", "Set the DNS server address")
	rootCmd.Flags().Bool("dnssec", false, "Validate DNSSEC locally")
	rootCmd.Flags().Bool("dot", false, "Use DNS over TLS")
	rootCmd.Flags().Bool("enable-autoplay", false, "Enable multimedia autoplay")
	rootCmd.Flags().Bool("expose-experimental-interfaces", false, "Expose experimental IDL interfaces")
	rootCmd.Flags().Bool("expose-internals-object", false, "Expose internals object")
	rootCmd.Flags().Bool("force-cpu-painting", false, "Force CPU painting, the same as --disable-features=gpu_painting")
	rootCmd.Flags().String("force-enable-features", "", "Turn on platform features despite the blocklist, where the system supports them")
	rootCmd.Flags().Bool("force-fontconfig", false, "Force using fontconfig for font loading")
	rootCmd.Flags().Bool("force-video-decoder-server", false, "Also decode video that has no hardware decoder in the VideoDecoderServer")
	rootCmd.Flags().StringArray("forget-extension", nil, "Forget the internal UUID of the WebExtension with the given ID, and the directory that the ID is bound to, so that the ID is free for an extension in another directory. May be specified multiple times.")
	rootCmd.Flags().String("headless", "", "Run Ladybird without a browser window. Mode may be 'screenshot' (default), 'layout-tree', 'text', 'manual', or 'terminal'.")
	rootCmd.Flags().BoolP("help", "h", false, "Display help message and exit")
	rootCmd.Flags().StringArray("load-extension", nil, "Load the WebExtension in the given unpacked directory, or in the given packed file such as an .xpi file. May be specified multiple times.")
	rootCmd.Flags().Bool("log-all-js-exceptions", false, "Log all JavaScript exceptions")
	rootCmd.Flags().String("max-site-request-servers", "", "How many RequestServers a session may have for the sites it visits, 0 to share one")
	rootCmd.Flags().BoolP("new-window", "n", false, "Force opening in a new window")
	rootCmd.Flags().Bool("private", false, "Make the window opened by --new-window private")
	rootCmd.Flags().String("profile", "", "Select or create a named profile")
	rootCmd.Flags().String("profile-output", "", "Write CPU profiler output to the given path")
	rootCmd.Flags().String("profile-path", "", "Use a self-contained profile at an absolute path")
	rootCmd.Flags().String("profile-process", "", "Profile the given process name (ladybird-render, ladybird-net, etc.)")
	rootCmd.Flags().String("profile-tool", "", "Select the profiler to use: 'callgrind' (default) or 'cpu'")
	rootCmd.Flags().String("replace-unresponsive-browser-from-before", "", "End a browser that is running for the profile if it is unresponsive and started before this time, and start in its place")
	rootCmd.Flags().String("resource-map", "", "Path to JSON file mapping URLs to local files")
	rootCmd.Flags().String("screenshot-delay", "", "Set the number of seconds to wait before taking a screenshot (only supported for headless screenshot mode)")
	rootCmd.Flags().String("screenshot-path", "", "Save screenshots to the given location (only supported for headless screenshot mode)")
	rootCmd.Flags().String("stats-log-dir", "", "Directory for process statistics (JSON lines)")
	rootCmd.Flags().Bool("temporary-profile", false, "Use a temporary profile that is removed on clean shutdown")
	rootCmd.Flags().Bool("test-mode", false, "Enable test mode")
	rootCmd.Flags().Bool("tuple-file-origins", false, "Treat file:// URLs as having tuple origins")
	rootCmd.Flags().String("ui-info", "", "What the UI tells the Hub to start with")
	rootCmd.Flags().String("ui-mach-server", "", "Mach server to get the connection to the UI from")
	rootCmd.Flags().String("ui-pid", "", "Process of the UI, which the Hub ends with")
	rootCmd.Flags().String("user-agent-preset", "", "Name of the User-Agent preset to use in place of the default User-Agent")
	rootCmd.Flags().Bool("version", false, "Print version")
	rootCmd.Flags().String("web-content-memory-limit", "", "How much memory a WebContent process may use before it is ended, 0 for no limit")
	rootCmd.Flags().String("window-height", "", "Set viewport height in pixels (default: 600) (currently only supported for headless mode)")
	rootCmd.Flags().String("window-width", "", "Set viewport width in pixels (default: 800) (currently only supported for headless mode)")

	rootCmd.Flag("headless").NoOptDefVal = " "
	rootCmd.Flag("devtools").NoOptDefVal = " "

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"certificate":           carapace.ActionFiles(),
		"content-blocker-list":  carapace.ActionFiles(),
		"debug-process":         action.ActionProcessNames(),
		"disable-features":      action.ActionFeatures().UniqueList(","),
		"dns-server":            net.ActionHosts(),
		"force-enable-features": action.ActionFeatures().UniqueList(","),
		"headless": carapace.ActionValuesDescribed(
			"layout-tree", "print the layout tree of a page",
			"manual", "keep running until manually stopped",
			"screenshot", "take a screenshot of a page (default)",
			"terminal", "render a page in the terminal",
			"text", "dump the text content of a page",
		),
		"load-extension":  carapace.ActionFiles(),
		"profile-output":  carapace.ActionFiles(),
		"profile-path":    carapace.ActionDirectories(),
		"profile-process": action.ActionProcessNames(),
		"profile-tool":    carapace.ActionValues("callgrind", "cpu"),
		"resource-map":    carapace.ActionFiles(),
		"screenshot-path": carapace.ActionFiles(),
		"stats-log-dir":   carapace.ActionDirectories(),
		"user-agent-preset": carapace.ActionValuesDescribed(
			"Chrome Android Mobile", "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Mobile Safari/537.36",
			"Chrome Linux Desktop", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36",
			"Chrome macOS Desktop", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36",
			"Firefox Android Mobile", "Mozilla/5.0 (Android 13; Mobile; rv:162.0) Gecko/162.0 Firefox/162.0",
			"Firefox Linux Desktop", "Mozilla/5.0 (X11; Linux x86_64; rv:162.0) Gecko/20100101 Firefox/162.0",
			"Firefox macOS Desktop", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:162.0) Gecko/20100101 Firefox/162.0",
			"Safari iOS Mobile", "Mozilla/5.0 (iPhone; CPU iPhone OS 27_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.3 Mobile/15E148 Safari/604.1",
			"Safari macOS Desktop", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.3 Safari/605.1.15",
		),
	})

	carapace.Gen(rootCmd).PositionalAnyCompletion(
		http.ActionUrls(),
	)
}
