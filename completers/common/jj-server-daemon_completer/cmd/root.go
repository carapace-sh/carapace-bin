package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "jj-server-daemon",
	Short: "Local two-tier caching gRPC proxy daemon for jj-server",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()

	rootCmd.Flags().StringSlice("allow-upstream", nil, "Optional allowlist of permitted upstream `jj-server` origins (comma-separated or repeatable; `--upstream` is automatically included when set)")
	rootCmd.Flags().String("cache-dir", "", "Local L2 content-addressed disk cache directory")
	rootCmd.Flags().Bool("disable-disk-cache", false, "Disable the L2 disk cache completely (true RAM-only L1 mode: never creates `cache_dir` or writes L2 object, staging, or scope-marker files). Distinct from `--max-disk-cache-mb 0`, which keeps L2 disk caching enabled while disabling automatic background LRU eviction")
	rootCmd.Flags().BoolP("help", "h", false, "Print help")
	rootCmd.Flags().String("idle-timeout", "1800", "Idle shutdown timeout in seconds (`0` disables automatic idle exit)")
	rootCmd.Flags().String("idle-timeout-secs", "1800", "Idle shutdown timeout in seconds (`0` disables automatic idle exit)")
	rootCmd.Flags().String("listen", "", "Optional loopback TCP bind address (for example `127.0.0.1:0` or `127.0.0.1:50055`); TCP clients must send the secret recorded in `daemon.json`")
	rootCmd.Flags().String("max-disk-cache-mb", "10240", "Maximum L2 disk cache size in MiB before automatic background LRU eviction (`0` disables automatic L2 disk-quota LRU eviction while keeping L2 disk caching active; use `--disable-disk-cache` for true RAM-only mode)")
	rootCmd.Flags().String("memory-cache-mb", "256", "Maximum L1 in-memory object cache capacity in MiB")
	rootCmd.Flags().String("server", "", "Optional default upstream `jj-server` URL when callers omit `x-jj-server-upstream`")
	rootCmd.Flags().String("socket", "", "Unix domain socket path on Linux and macOS")
	rootCmd.Flags().String("state-dir", "", "Directory storing runtime discovery metadata (`daemon.json` and `daemon.stats.json`)")
	rootCmd.Flags().String("upstream", "", "Optional default upstream `jj-server` URL when callers omit `x-jj-server-upstream`")
	rootCmd.Flag("idle-timeout").Hidden = true
	rootCmd.Flag("server").Hidden = true

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"cache-dir": carapace.ActionDirectories(),
		"socket":    carapace.ActionFiles(),
		"state-dir": carapace.ActionDirectories(),
	})
}
