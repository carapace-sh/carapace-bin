package git

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace"
)

func TestActionNotes(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}

	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			repo := t.TempDir()
			run := func(args ...string) string {
				t.Helper()
				args = append([]string{"-C", repo, "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)
				output, err := exec.Command("git", args...).CombinedOutput()
				if err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, output)
				}
				return strings.TrimSpace(string(output))
			}
			run("init", "--quiet", "--object-format="+format)
			run("commit", "--quiet", "--allow-empty", "--message=init")
			run("notes", "add", "--message=note")
			commit := run("rev-parse", "HEAD")

			b, err := json.Marshal(ActionNotes().Invoke(carapace.Context{Dir: repo}))
			if err != nil {
				t.Fatal(err)
			}
			var export struct {
				Values []struct {
					Value string `json:"value"`
				} `json:"values"`
			}
			if err := json.Unmarshal(b, &export); err != nil {
				t.Fatal(err)
			}
			if len(export.Values) != 1 || export.Values[0].Value != commit[:8] {
				t.Fatalf("expected value %q in %s", commit[:8], b)
			}
		})
	}
}
