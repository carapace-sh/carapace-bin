package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/carapace-sh/carapace"
	tangled "github.com/carapace-sh/carapace-bin/pkg/actions/tools/tangled"
	"github.com/carapace-sh/carapace-bridge/pkg/actions/bridge"
	"github.com/carapace-sh/carapace/pkg/style"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var rootCmd = &cobra.Command{
	Use:   "tangled",
	Short: "Work with Tangled repositories, issues and pull requests from the terminal",
	Long:  "https://tangled.org/",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	carapace.Gen(rootCmd).Standalone()
	rootCmd.AddGroup(
		&cobra.Group{ID: "plugin", Title: "Plugin commands"},
	)

	rootCmd.PersistentFlags().String("appview", "", "Appview to read from [config: api.appview, env: TANGLED_APPVIEW]")
	rootCmd.PersistentFlags().String("color", "", "When to colorize output [config: ui.color]")
	rootCmd.PersistentFlags().StringSlice("config", nil, "Set a config option for this command, such as ui.color=never (can be repeated)")
	rootCmd.PersistentFlags().StringSlice("config-file", nil, "Read additional config from a TOML file, after the user config (can be repeated)")
	rootCmd.Flags().BoolP("help", "h", false, "Print help (see more with '--help')")
	rootCmd.PersistentFlags().String("knot-url", "", "Send knot writes here instead of to the repository's knot")
	rootCmd.PersistentFlags().Bool("no-pager", false, "Disable the pager [config: ui.pager, ui.diff-pager]")
	rootCmd.PersistentFlags().String("oauth-client-id", "", "OAuth client ID to log in with, or `loopback` for a development client")
	rootCmd.PersistentFlags().String("plc-url", "https://plc.directory", "PLC directory used to verify the account an OAuth login returns")
	rootCmd.PersistentFlags().BoolP("quiet", "q", false, "Silence status messages and hints")
	rootCmd.PersistentFlags().StringP("repo", "R", "", "Repository to work with: OWNER/NAME, a Tangled URL or a DID")
	rootCmd.PersistentFlags().String("spindle-url", "", "Send pipeline and secret calls here instead of to the repository's spindle")
	rootCmd.PersistentFlags().StringP("user", "u", "", "Account to act as: the handle or DID of an account you've logged in with")
	rootCmd.PersistentFlags().CountP("verbose", "v", "Print logs to stderr; repeat for more detail [env: TANGLED_LOG]")
	rootCmd.Flags().BoolP("version", "V", false, "Print version")
	rootCmd.PersistentFlags().String("web-url", "", "Base URL for printed web links [config: web.url, env: TANGLED_WEB]")

	carapace.Gen(rootCmd).FlagCompletion(carapace.ActionMap{
		"color":       carapace.ActionValues("always", "auto", "never").StyleF(style.ForKeyword),
		"config":      tangled.ActionConfig(),
		"config-file": carapace.ActionFiles(),
		"repo":        tangled.ActionRepos(),
		"user":        tangled.ActionAccounts(),
	})

	carapace.Gen(rootCmd).PreInvoke(func(cmd *cobra.Command, flag *pflag.Flag, action carapace.Action) carapace.Action {
		return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			if f := rootCmd.Flag("repo"); f.Changed {
				c.Setenv("TANGLED_REPO", f.Value.String())
			}
			if f := rootCmd.Flag("user"); f.Changed {
				c.Setenv("TANGLED_USER", f.Value.String())
			}
			if f := rootCmd.Flag("appview"); f.Changed {
				c.Setenv("TANGLED_APPVIEW", f.Value.String())
			}
			return action.Invoke(c).ToA()
		})
	})

	rootCmd.Flag("knot-url").Hidden = true
	rootCmd.Flag("oauth-client-id").Hidden = true
	rootCmd.Flag("plc-url").Hidden = true
	rootCmd.Flag("spindle-url").Hidden = true

	carapace.Gen(rootCmd).PreRun(func(cmd *cobra.Command, args []string) {
		known := map[string]bool{}
		for _, subcommand := range cmd.Root().Commands() {
			known[subcommand.Name()] = true
			for _, alias := range subcommand.Aliases {
				known[alias] = true
			}
		}
		for _, name := range plugins(known) {
			pluginCmd := &cobra.Command{
				Use:                name,
				Short:              "plugin",
				GroupID:            "plugin",
				DisableFlagParsing: true,
				Run:                func(cmd *cobra.Command, args []string) {},
			}
			carapace.Gen(pluginCmd).PositionalAnyCompletion(
				bridge.ActionCarapaceBin("tangled-" + name),
			)
			cmd.Root().AddCommand(pluginCmd)
		}
	})
}

func plugins(known map[string]bool) []string {
	names := []string{}
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), "tangled-") {
				continue
			}
			plugin := strings.TrimSuffix(strings.TrimPrefix(entry.Name(), "tangled-"), suffix)
			if plugin == "" || known[plugin] || slices.Contains(names, plugin) {
				continue
			}
			if _, err := exec.LookPath(filepath.Join(dir, entry.Name())); err == nil {
				names = append(names, plugin)
			}
		}
	}
	return names
}
