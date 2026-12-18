//go:build unix

package shell

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace"
)

// stateDirPath creates the expected <runtime>/<Scope>/<uid>/<pid>
// layout and returns the pid directory.
func stateDirPath(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "carapace", "state", "12345", "4321")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestReadShellKeyStateDir(t *testing.T) {
	dir := stateDirPath(t)
	if err := os.WriteFile(filepath.Join(dir, "functions"), []byte("foo\n_bar\n\nbaz\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CARAPACE_STATE_DIR", dir)
	t.Setenv("CARAPACE_SHELL_FUNCTIONS", "fallback")

	got := readShellKey("functions")
	want := []string{"foo", "_bar", "baz"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestReadShellKeyEnvFallback(t *testing.T) {
	t.Setenv("CARAPACE_STATE_DIR", "")
	t.Setenv("CARAPACE_SHELL_BUILTINS", "echo cd")

	got := readShellKey("builtins")
	want := []string{"echo", "cd"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestReadShellKeyInvalidStateDir(t *testing.T) {
	t.Setenv("CARAPACE_STATE_DIR", "relative/path")
	t.Setenv("CARAPACE_SHELL_ALIASES", "ll")

	got := readShellKey("aliases")
	want := []string{"ll"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestReadShellKeyMissingFileFallsBack(t *testing.T) {
	dir := stateDirPath(t)
	t.Setenv("CARAPACE_STATE_DIR", dir)
	t.Setenv("CARAPACE_SHELL_JOBS", "%1 %2")

	got := readShellKey("jobs")
	want := []string{"%1", "%2"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestReadShellKeyRejectsSymlink(t *testing.T) {
	dir := stateDirPath(t)
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "functions")); err != nil {
		t.Skip(err)
	}
	t.Setenv("CARAPACE_STATE_DIR", dir)
	t.Setenv("CARAPACE_SHELL_FUNCTIONS", "fallback")

	got := readShellKey("functions")
	want := []string{"fallback"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestReadShellKeySizeLimit(t *testing.T) {
	dir := stateDirPath(t)
	if err := os.WriteFile(filepath.Join(dir, "functions"), []byte(strings.Repeat("a\n", maxStateLines+10)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CARAPACE_STATE_DIR", dir)

	got := readShellKey("functions")
	if len(got) != maxStateLines {
		t.Fatalf("got %d want %d", len(got), maxStateLines)
	}
}

type exportedAction struct {
	Values []exportedValue `json:"Values"`
}

type exportedValue struct {
	Uid string `json:"uid"`
}

func TestActionUids(t *testing.T) {
	dir := stateDirPath(t)
	files := map[string]string{
		"aliases":   "ll\n",
		"builtins":  "echo\n",
		"functions": "my_func\n",
		"jobs":      "%1\n",
		"variables": "PATH\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("CARAPACE_STATE_DIR", dir)
	t.Setenv("CARAPACE_SHELL", "bash")

	for _, tc := range []struct {
		action carapace.Action
		uid    string
	}{
		{ActionAliases(), "bash://alias/ll"},
		{ActionBuiltins(), "bash://builtin/echo"},
		{ActionFunctions(true), "bash://function/my_func"},
		{ActionJobSpecs(), "bash://job/1"},
		{ActionVariables(), "bash://variable/PATH"},
	} {
		b, err := json.Marshal(tc.action.Invoke(carapace.NewContext("")))
		if err != nil {
			t.Fatal(err)
		}
		var exported exportedAction
		if err := json.Unmarshal(b, &exported); err != nil {
			t.Fatal(err)
		}
		vals := exported.Values
		if len(vals) != 1 {
			t.Fatalf("got %v values", len(vals))
		}
		if vals[0].Uid != tc.uid {
			t.Errorf("got %v want %v", vals[0].Uid, tc.uid)
		}
	}
}
