package git_test

import (
	"os/exec"
	"testing"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/actions/tools/git"
	"github.com/carapace-sh/carapace/pkg/sandbox"
	"github.com/carapace-sh/carapace/pkg/style"
)

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com"}, args...)...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

// git quotes paths containing spaces or non-ascii characters unless `-z` is used.
func TestActionChangesQuotedPaths(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return git.ActionChanges(git.ChangeOpts{}.Default())
	})(func(s *sandbox.Sandbox) {
		s.Files(
			"my file.txt", "a",
			"café.txt", "b",
			"plain.txt", "c",
			"old name.txt", "d",
		)
		runGit(t, s.Dir(), "init", "--quiet")
		runGit(t, s.Dir(), "add", ".")
		runGit(t, s.Dir(), "commit", "--quiet", "-m", "init")
		s.Files(
			"my file.txt", "changed",
			"café.txt", "changed",
			"plain.txt", "changed",
			"new ünicode.txt", "e",
		)
		runGit(t, s.Dir(), "mv", "old name.txt", "renamed to.txt")

		s.Run("").Expect(carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			return carapace.ActionStyledValuesDescribed(
				"café.txt", " M", style.ForPath("café.txt", c),
				"my file.txt", " M", style.ForPath("my file.txt", c),
				"new ünicode.txt", "??", style.ForPath("new ünicode.txt", c),
				"plain.txt", " M", style.ForPath("plain.txt", c),
				"renamed to.txt", "R ", style.ForPath("renamed to.txt", c),
			).Tag("changes")
		}))
	})
}

func TestActionUnmergedFilesQuotedPaths(t *testing.T) {
	sandbox.Action(t, func() carapace.Action {
		return git.ActionUnmergedFiles()
	})(func(s *sandbox.Sandbox) {
		commit := func(content string) {
			s.Files("my file.txt", content, "café.txt", content, "plain.txt", content)
			runGit(t, s.Dir(), "add", ".")
			runGit(t, s.Dir(), "commit", "--quiet", "-m", content)
		}
		runGit(t, s.Dir(), "init", "--quiet", "--initial-branch=main")
		commit("base")
		runGit(t, s.Dir(), "checkout", "--quiet", "-b", "other")
		commit("theirs")
		runGit(t, s.Dir(), "checkout", "--quiet", "main")
		commit("ours")
		cmd := exec.Command("git", "-c", "user.name=test", "-c", "user.email=test@example.com", "merge", "other")
		cmd.Dir = s.Dir()
		if err := cmd.Run(); err == nil {
			t.Fatal("expected a merge conflict")
		}

		s.Run("").Expect(carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			return carapace.ActionValues("café.txt", "my file.txt", "plain.txt").StyleF(style.ForPath)
		}))
	})
}

func TestActionRefChangesAndFilesQuotedPaths(t *testing.T) {
	setup := func(s *sandbox.Sandbox) {
		s.Files("README.md", "a")
		runGit(t, s.Dir(), "init", "--quiet")
		runGit(t, s.Dir(), "add", ".")
		runGit(t, s.Dir(), "commit", "--quiet", "-m", "init")
		s.Files("my docs/plain.md", "b", "my file.txt", "c", "café.txt", "d")
		runGit(t, s.Dir(), "add", ".")
		runGit(t, s.Dir(), "commit", "--quiet", "-m", "add")
	}

	sandbox.Action(t, func() carapace.Action {
		return git.ActionRefChanges("HEAD")
	})(func(s *sandbox.Sandbox) {
		setup(s)
		s.Run("").Expect(carapace.ActionValues("café.txt", "my docs/plain.md", "my file.txt").
			StyleF(style.ForPathExt).
			Tag("ref changes"))
	})

	sandbox.Action(t, func() carapace.Action {
		return git.ActionRefFiles("HEAD")
	})(func(s *sandbox.Sandbox) {
		setup(s)
		s.Run("").Expect(carapace.ActionValues("README.md", "café.txt", "my docs/", "my file.txt").
			NoSpace().
			StyleF(style.ForPathExt).
			Tag("ref files"))
	})
}
