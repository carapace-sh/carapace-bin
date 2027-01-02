package cmd

import (
	"os/exec"
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/sandbox"
	"github.com/spf13/cobra"
)

func TestCheckoutUnstagedFile(t *testing.T) {
	sandbox.Command(t, func() *cobra.Command { return rootCmd })(func(s *sandbox.Sandbox) {
		git := func(args ...string) {
			cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
			cmd.Dir = s.Dir()
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v: %s", args, err, out)
			}
		}
		git("init", "-q")
		s.Files("AGENTS.md", "initial\n", "README.md", "initial\n")
		git("add", ".")
		git("commit", "-q", "-m", "initial")
		s.Files("AGENTS.md", "modified\n")

		s.Run("checkout", "AG").
			Expect(carapace.ActionValuesDescribed("AGENTS.md", " M").Tag("changes"))
	})
}
