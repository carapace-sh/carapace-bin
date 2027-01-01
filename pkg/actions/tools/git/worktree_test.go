package git

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace"
)

func TestActionWorktrees(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	repo := filepath.Join(dir, "repo")
	linked := filepath.Join(dir, "my feature")
	run := func(args ...string) {
		t.Helper()
		args = append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)
		if output, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	run("init", "--quiet", "--initial-branch=main", repo)
	run("-C", repo, "commit", "--quiet", "--allow-empty", "--message=init")
	run("-C", repo, "worktree", "add", "--quiet", "-b", "feature", linked)

	actual := ActionWorktrees().Invoke(carapace.Context{Dir: repo})
	b, err := json.Marshal(actual)
	if err != nil {
		t.Fatal(err)
	}
	var export struct {
		Values []struct {
			Value       string `json:"value"`
			Description string `json:"description"`
		} `json:"values"`
	}
	if err := json.Unmarshal(b, &export); err != nil {
		t.Fatal(err)
	}

	resolved, err := filepath.EvalSymlinks(linked)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range export.Values {
		if value.Value == filepath.ToSlash(resolved) {
			if !strings.HasSuffix(value.Description, " [feature]") {
				t.Fatalf("unexpected description %q", value.Description)
			}
			return
		}
	}
	t.Fatalf("expected value %q in %s", resolved, b)
}
