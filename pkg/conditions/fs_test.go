package conditions

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/carapace-sh/carapace"
)

func TestConditionParentUsesContextDir(t *testing.T) {
	root := t.TempDir()
	marker := ".carapace-parent-marker"
	if err := os.WriteFile(filepath.Join(root, marker), []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	c := carapace.NewContext()
	c.Dir = sub
	if !ConditionParent(marker)(c) {
		t.Fatalf("ConditionParent(%q) returned false for context Dir=%q", marker, sub)
	}

	emptyDir := t.TempDir()
	cEmpty := carapace.NewContext()
	cEmpty.Dir = emptyDir
	if ConditionParent("go.mod")(cEmpty) {
		t.Fatalf("ConditionParent(\"go.mod\") returned true for empty Dir=%q (leaked process cwd)", emptyDir)
	}
}
