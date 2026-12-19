package git

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace"
)

type commitInvokedValue struct {
	Value       string `json:"value"`
	Description string `json:"description"`
}

func decodeCommitValues(t *testing.T, actual carapace.InvokedAction) []commitInvokedValue {
	t.Helper()
	b, err := json.Marshal(actual)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Values []commitInvokedValue `json:"values"`
	}
	if err := json.Unmarshal(b, &payload); err != nil {
		t.Fatal(err)
	}
	return payload.Values
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(),
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestActionCommitsLongAbbrev(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "core.abbrev", "12")
	runGit(t, dir, "commit", "--allow-empty", "-m", "initial commit")
	wantHash := runGit(t, dir, "rev-parse", "--short=12", "HEAD")

	ctx := carapace.NewContext()
	ctx.Dir = dir

	recent := decodeCommitValues(t, ActionRecentCommits(10).Invoke(ctx))
	if len(recent) != 1 {
		t.Fatalf("ActionRecentCommits() returned %d values: %+v", len(recent), recent)
	}
	if recent[0].Value != wantHash {
		t.Fatalf("ActionRecentCommits() hash = %q, want %q", recent[0].Value, wantHash)
	}
	if recent[0].Description != "initial commit" {
		t.Fatalf("ActionRecentCommits() description = %q, want %q", recent[0].Description, "initial commit")
	}

	refCommits := decodeCommitValues(t, ActionRefCommits("HEAD").Invoke(ctx))
	if len(refCommits) != 1 {
		t.Fatalf("ActionRefCommits() returned %d values: %+v", len(refCommits), refCommits)
	}
	if refCommits[0].Value != "HEAD~00" {
		t.Fatalf("ActionRefCommits() value = %q, want %q", refCommits[0].Value, "HEAD~00")
	}
	if refCommits[0].Description != "initial commit" {
		t.Fatalf("ActionRefCommits() description = %q, want %q", refCommits[0].Description, "initial commit")
	}
}

func TestActionCommitsShortAbbrevEmptyMessage(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "core.abbrev", "4")
	runGit(t, dir, "commit", "--allow-empty", "--allow-empty-message", "-m", "")
	wantHash := runGit(t, dir, "rev-parse", "--short=4", "HEAD")

	ctx := carapace.NewContext()
	ctx.Dir = dir

	recent := decodeCommitValues(t, ActionRecentCommits(10).Invoke(ctx))
	if len(recent) != 1 {
		t.Fatalf("ActionRecentCommits() returned %d values: %+v", len(recent), recent)
	}
	if recent[0].Value != wantHash || recent[0].Description != "" {
		t.Fatalf("ActionRecentCommits() = %+v, want hash %q with empty description", recent[0], wantHash)
	}

	refCommits := decodeCommitValues(t, ActionRefCommits("HEAD").Invoke(ctx))
	if len(refCommits) != 1 {
		t.Fatalf("ActionRefCommits() returned %d values: %+v", len(refCommits), refCommits)
	}
	if refCommits[0].Value != "HEAD~00" || refCommits[0].Description != "" {
		t.Fatalf("ActionRefCommits() = %+v, want HEAD~00 with empty description", refCommits[0])
	}
}
