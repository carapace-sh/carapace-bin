package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var quotaCmd = &cobra.Command{
	Use:   "quota",
	Short: "manage resource quotas for repos and users",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(quotaCmd).Standalone()

	quotaCmd.Flags().BoolP("help", "h", false, "show help")
	rootCmd.AddCommand(quotaCmd)
}
