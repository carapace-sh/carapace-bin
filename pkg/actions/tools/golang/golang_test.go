package golang

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func marshalInvoked(t *testing.T, action carapace.Action, dir string) string {
	t.Helper()
	raw, err := json.Marshal(action.Invoke(carapace.Context{Dir: dir}))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestActionsStayInsideDirWithoutModuleOrGitRoot(t *testing.T) {
	parent := t.TempDir()
	work := filepath.Join(parent, "work")
	sibling := filepath.Join(parent, "sibling")

	writeTestFile(t, filepath.Join(work, "main.go"), "//go:build worktag\n\npackage p\n\nfunc WorkFunc() {}\n")
	writeTestFile(t, filepath.Join(sibling, "main.go"), "//go:build siblingtag\n\npackage p\n\nfunc SiblingFunc() {}\n")

	t.Run("no go.mod or .git", func(t *testing.T) {
		tags := marshalInvoked(t, ActionBuildTags(), work)
		if !strings.Contains(tags, `"worktag"`) {
			t.Fatalf("expected worktag in %s", tags)
		}
		if strings.Contains(tags, `"siblingtag"`) {
			t.Fatalf("unexpected siblingtag leaked from parent directory in %s", tags)
		}

		funcs := marshalInvoked(t, ActionFuncs(), work)
		if !strings.Contains(funcs, `"WorkFunc"`) {
			t.Fatalf("expected WorkFunc in %s", funcs)
		}
		if strings.Contains(funcs, `"SiblingFunc"`) {
			t.Fatalf("unexpected SiblingFunc leaked from parent directory in %s", funcs)
		}
	})

	t.Run("with go.mod in parent", func(t *testing.T) {
		writeTestFile(t, filepath.Join(parent, "go.mod"), "module example.com/test\n")

		tags := marshalInvoked(t, ActionBuildTags(), work)
		if !strings.Contains(tags, `"worktag"`) || !strings.Contains(tags, `"siblingtag"`) {
			t.Fatalf("expected both module tags in %s", tags)
		}

		funcs := marshalInvoked(t, ActionFuncs(), work)
		if !strings.Contains(funcs, `"WorkFunc"`) || !strings.Contains(funcs, `"SiblingFunc"`) {
			t.Fatalf("expected both module funcs in %s", funcs)
		}
	})
}
