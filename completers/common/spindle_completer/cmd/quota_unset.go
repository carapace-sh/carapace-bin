package cmd

import (
	"github.com/carapace-sh/carapace"
	action "github.com/carapace-sh/carapace-bin/completers/common/spindle_completer/cmd/action"
	"github.com/spf13/cobra"
)

var quota_unsetCmd = &cobra.Command{
	Use:   "unset",
	Short: "remove a custom limit and go back to the defaults",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(quota_unsetCmd).Standalone()

	quota_unsetCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	quota_unsetCmd.Flags().BoolP("help", "h", false, "show help")
	quota_unsetCmd.Flags().String("resource", "", "resource to limit (e.g. workflows, cache_storage_bytes)")
	quotaCmd.AddCommand(quota_unsetCmd)

	carapace.Gen(quota_unsetCmd).FlagCompletion(carapace.ActionMap{
		"db": carapace.ActionFiles(),
		"resource": carapace.ActionValuesDescribed(
			"cache_storage_bytes", "cache storage limit in bytes (value given in MiB)",
			"ci_minutes_monthly", "CI minutes per month",
			"disk_mib", "disk space in MiB",
			"memory_mib", "memory in MiB",
			"vcpus", "vCPUs",
			"webhooks", "webhooks",
			"workflow_disk_mib", "per-workflow disk space in MiB",
			"workflow_memory_mib", "per-workflow memory in MiB",
			"workflow_vcpus", "per-workflow vCPU limit",
			"workflows", "concurrent workflows",
		),
	})

	carapace.Gen(quota_unsetCmd).PositionalCompletion(
		action.ActionDids(quota_unsetCmd),
	)
}
