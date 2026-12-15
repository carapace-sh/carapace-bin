package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var daemon_startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the local `jj-server-daemon` background proxy",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(daemon_startCmd).Standalone()

	daemon_startCmd.Flags().BoolP("help", "h", false, "Print help")
	daemon_startCmd.Flags().String("idle-timeout-secs", "", "Optional idle shutdown timeout in seconds (`0` disables idle exit)")
	daemon_startCmd.Flags().String("listen", "", "Optional loopback TCP address override (for example `127.0.0.1:50055`)")
	daemon_startCmd.Flags().String("max-disk-cache-mb", "", "Optional L2 disk cache quota in MiB (`0` disables automatic background L2 LRU eviction)")
	daemon_startCmd.Flags().String("socket", "", "Optional Unix domain socket override")
	daemon_startCmd.Flags().String("upstream", "", "Optional default upstream `jj-server` URL")
	daemonCmd.AddCommand(daemon_startCmd)

	carapace.Gen(daemon_startCmd).FlagCompletion(carapace.ActionMap{
		"socket": carapace.ActionFiles(),
	})
}
