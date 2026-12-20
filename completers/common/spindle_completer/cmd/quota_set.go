package cmd

import (
	"github.com/carapace-sh/carapace"
	action "github.com/carapace-sh/carapace-bin/completers/common/spindle_completer/cmd/action"
	"github.com/spf13/cobra"
)

var quota_setCmd = &cobra.Command{
	Use:   "set",
	Short: "give a repo or user a custom limit",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(quota_setCmd).Standalone()

	quota_setCmd.Flags().String("db", "spindle.db", "path to the spindle sqlite db [env: SPINDLE_SERVER_DB_PATH]")
	quota_setCmd.Flags().BoolP("help", "h", false, "show help")
	quota_setCmd.Flags().Int("limit", 0, "new limit (MiB for cache_storage_bytes and every *_mib resource)")
	quota_setCmd.Flags().String("resource", "", "resource to limit (e.g. workflows, cache_storage_bytes)")
	quota_setCmd.Flags().Bool("unlimited", false, "remove the limit entirely")
	quotaCmd.AddCommand(quota_setCmd)

	carapace.Gen(quota_setCmd).FlagCompletion(carapace.ActionMap{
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

	carapace.Gen(quota_setCmd).PositionalCompletion(
		action.ActionDids(quota_setCmd),
	)
}
