package cmd

import (
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

var workspace_deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Remove a server-tracked workspace metadata entry from `WorkspaceService` (does not remove the workspace from repository history; run `jj workspace forget <name>` to forget it from views)",
	Run:   func(cmd *cobra.Command, args []string) {},
}

func init() {
	carapace.Gen(workspace_deleteCmd).Standalone()

	workspace_deleteCmd.Flags().BoolP("help", "h", false, "Print help")
	workspace_deleteCmd.Flags().String("repo-dir", "", "Optional workspace directory (defaults to current directory)")
	workspaceCmd.AddCommand(workspace_deleteCmd)

	carapace.Gen(workspace_deleteCmd).FlagCompletion(carapace.ActionMap{
		"repo-dir": carapace.ActionDirectories(),
	})

	carapace.Gen(workspace_deleteCmd).PositionalCompletion(
		carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			dir, err := workspace_deleteCmd.Flags().GetString("repo-dir")
			if err != nil {
				return carapace.ActionMessage(err.Error())
			}

			args := []string{"--color", "never", "--ignore-working-copy"}
			if dir != "" {
				args = append(args, "--repository", dir)
			}
			args = append(args, "workspace", "list", "--no-graph", "--template", `name ++ "\t" ++ target.description().first_line() ++ "\n"`)
			return carapace.ActionExecCommandE("jj", args...)(func(output []byte, err error) carapace.Action {
				if err != nil {
					return carapace.ActionValues()
				}

				vals := make([]string, 0)
				for _, line := range strings.Split(string(output), "\n") {
					line = strings.TrimRight(line, "\r\n")
					if strings.TrimSpace(line) == "" {
						continue
					}
					name, desc, _ := strings.Cut(line, "\t")
					vals = append(vals, strings.TrimSpace(name), strings.TrimSpace(desc))
				}
				return carapace.ActionValuesDescribed(vals...).Tag("workspaces")
			})
		}),
	)
}
