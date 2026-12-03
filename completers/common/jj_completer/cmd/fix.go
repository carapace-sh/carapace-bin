package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	"github.com/spf13/cobra"
)

var fixCmd = &cobra.Command{
	Use:   "fix [OPTIONS]",
	Short: "Update files with formatting fixes or other changes",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(fixCmd).Standalone()

	fixCmd.Flags().BoolP("all-lines", "a", false, "Format all lines instead of only modified lines")
	fixCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	fixCmd.Flags().Bool("include-unchanged-files", false, "Fix unchanged files in addition to changed ones. If no paths are specified, all files in the repo will be fixed")
	fixCmd.Flags().StringSliceP("revision", "r", nil, "Unsupported option; use `--source` / `-s` instead")
	fixCmd.Flags().StringSlice("revisions", nil, "Unsupported option; use `--source` / `-s` instead")
	fixCmd.Flags().StringSliceP("source", "s", nil, "Fix files in the specified revision(s) and their descendants. If no revisions are specified, this defaults to the `revsets.fix` setting, or `reachable(@, mutable())` if it is not set")
	fixCmd.Flag("revision").Hidden = true
	fixCmd.Flag("revisions").Hidden = true
	rootCmd.AddCommand(fixCmd)

	carapace.Gen(fixCmd).FlagCompletion(carapace.ActionMap{
		"source": jj.ActionRevsets(jj.RevOpts{}.Default()),
	})

	carapace.Gen(fixCmd).PositionalAnyCompletion(
		carapace.ActionFiles().FilterArgs(),
	)
}
