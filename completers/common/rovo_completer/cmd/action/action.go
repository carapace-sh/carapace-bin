package action

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/carapace-sh/carapace"
)

// ActionSessions completes session UUIDs from the local session store
//
//	abc-123 (Fix the login bug)
func ActionSessions() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		home, err := os.UserHomeDir()
		if err != nil {
			return carapace.ActionMessage(err.Error())
		}

		vals := make([]string, 0)
		for _, base := range []string{".rovo", ".rovodev"} {
			sessions := filepath.Join(home, base, "sessions")
			entries, err := os.ReadDir(sessions)
			if err != nil {
				continue
			}
			for _, entry := range entries {
				metadata := filepath.Join(sessions, entry.Name(), "metadata.json")
				if _, err := os.Stat(metadata); err != nil || !entry.IsDir() {
					continue
				}

				description := ""
				if content, err := os.ReadFile(metadata); err == nil {
					var m map[string]any
					if json.Unmarshal(content, &m) == nil {
						if title, ok := m["title"].(string); ok {
							description = title
						}
					}
				}
				vals = append(vals, entry.Name(), description)
			}
		}
		return carapace.ActionValuesDescribed(vals...).Unique()
	})
}

// ActionWorktrees completes names of reconnectable rovo worktrees
//
//	feature-branch-cleanup
func ActionWorktrees() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		dirs := []string{c.Dir}
		if output, err := c.Command("git", "rev-parse", "--show-toplevel").Output(); err == nil {
			if toplevel := strings.TrimSpace(string(output)); toplevel != "" && toplevel != c.Dir {
				dirs = []string{toplevel, c.Dir}
			}
		}

		vals := make([]string, 0)
		for _, dir := range dirs {
			for _, base := range []string{".rovo", ".rovodev"} {
				entries, err := os.ReadDir(filepath.Join(dir, base, "worktrees"))
				if err != nil {
					continue
				}
				for _, entry := range entries {
					if entry.IsDir() {
						vals = append(vals, entry.Name())
					}
				}
			}
		}
		return carapace.ActionValues(vals...).Unique()
	})
}
