package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace/pkg/sandbox"
	"github.com/carapace-sh/carapace/pkg/style"
)

func TestInvokeFlags(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace-bin/cmd/carapace")(func(s *sandbox.Sandbox) {
		s.Run("tail", "export", "tail", "--fo").
			Expect(carapace.ActionStyledValuesDescribed(
				"--follow", "output appended data as the file grows", style.Yellow,
			).Tag("longhand flags").
				NoSpace('.').
				Usage("carapace [flags] [COMPLETER] [bash|elvish|fish|nushell|oil|powershell|tcsh|xonsh|zsh]")) // TODO fix usage

		s.Run("tail", "export", "tail", "--follow=").
			Expect(carapace.ActionValues(
				"name",
				"descriptor",
			).Prefix("--follow=").
				Usage("output appended data as the file grows"))
	})
}

func TestInvokePositional(t *testing.T) {
	sandbox.Package(t, "github.com/carapace-sh/carapace-bin/cmd/carapace")(func(s *sandbox.Sandbox) {
		s.Run("git", "export", "git", "checko").
			Expect(carapace.Batch(
				carapace.ActionValuesDescribed(
					"checkout", "Switch branches or restore working tree files",
				).Style(style.Blue).
					Tag("main commands"),
				carapace.ActionValuesDescribed(
					"checkout-index", "Copy files from the index to the working tree",
				).Style(style.Of(style.Dim, style.Yellow)).
					Tag("low-level manipulator commands"),
			).ToA().
				Usage("carapace [flags] [COMPLETER] [bash|elvish|fish|nushell|oil|powershell|tcsh|xonsh|zsh]")) // TODO fix usage
	})
}

func TestInvokeGitDiffIndexPaths(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}

	run := func(dir, name string, args ...string) []byte {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), name, args...)
		cmd.Dir = dir
		cmd.Env = append(cmd.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull, "CARAPACE_SANDBOX=")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, output)
		}
		return output
	}

	binary := filepath.Join(t.TempDir(), "git-completer.exe")
	run("", "go", "build", "-o", binary, "github.com/carapace-sh/carapace-bin/completers/common/git_completer")
	repo := t.TempDir()
	run(repo, "git", "init", "-q")
	for _, name := range []string{"deleted file.txt", "unchanged.txt"} {
		if err := os.WriteFile(filepath.Join(repo, name), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	run(repo, "git", "add", ".")
	tree := strings.TrimSpace(string(run(repo, "git", "write-tree")))
	run(repo, "git", "rm", "-fq", "deleted file.txt")

	for _, tail := range [][]string{{""}, {"--", ""}} {
		args := append([]string{"_carapace", "export", "git", "diff-index", tree}, tail...)
		output := run(repo, binary, args...)
		var result struct{ Values []struct{ Value string } }
		if err := json.Unmarshal(output, &result); err != nil {
			t.Fatalf("invalid completion output: %v\n%s", err, output)
		}
		var paths []string
		for _, item := range result.Values {
			paths = append(paths, item.Value)
		}
		if !slices.Equal(paths, []string{"deleted file.txt"}) {
			t.Errorf("diff-index <tree> %v: got %q, want [\"deleted file.txt\"]", tail, paths)
		}
	}
}
