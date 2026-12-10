package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/defaults"
	"github.com/spf13/cobra"
)

var writeCmd = &cobra.Command{
	Use:   "write",
	Short: "Write the value for the given key",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(writeCmd).Standalone()
	writeCmd.Flags().BoolS("array", "array", false, "Write an array")
	writeCmd.Flags().BoolS("array-add", "array-add", false, "Append to an array")
	writeCmd.Flags().BoolS("bool", "bool", false, "Write a boolean value")
	writeCmd.Flags().BoolS("data", "data", false, "Write raw data (hex)")
	writeCmd.Flags().BoolS("date", "date", false, "Write a date")
	writeCmd.Flags().BoolS("float", "float", false, "Write a float value")
	writeCmd.Flags().BoolS("int", "int", false, "Write an integer value")
	writeCmd.Flags().BoolS("string", "string", false, "Write a string value")
	rootCmd.AddCommand(writeCmd)
	carapace.Gen(writeCmd).PositionalCompletion(
		defaults.ActionDomains(),
	)
}
