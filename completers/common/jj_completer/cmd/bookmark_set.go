package cmd

import (
	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-jjlex/pkg/actions/tools/jj"
	"github.com/spf13/cobra"
)

var bookmark_setCmd = &cobra.Command{
	Use:     "set",
	Short:   "Create a new bookmark, or update an existing one by name",
	Aliases: []string{"s"},
	Run:     func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(bookmark_setCmd).Standalone()

	bookmark_setCmd.Flags().BoolP("allow-backwards", "B", false, "Allow moving the bookmark backwards or sideways")
	bookmark_setCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	bookmark_setCmd.Flags().StringP("revision", "r", "@", "The bookmark's target revision")
	bookmark_setCmd.Flags().String("to", "@", "The bookmark's target revision")
	bookmark_setCmd.Flag("allow-backwards").Hidden = true
	bookmarkCmd.AddCommand(bookmark_setCmd)

	carapace.Gen(bookmark_setCmd).FlagCompletion(carapace.ActionMap{
		"revision": jj.ActionRevsets(jj.RevOpts{}.Default()),
		"to":       jj.ActionRevsets(jj.RevOpts{}.Default()),
	})

	carapace.Gen(bookmark_setCmd).PositionalAnyCompletion(
		jj.ActionLocalBookmarks().FilterArgs(),
	)
}
