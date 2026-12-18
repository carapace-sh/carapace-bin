package completer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadSpecsVariantIsolation(t *testing.T) {
	dir := t.TempDir()

	mycmdDir := filepath.Join(dir, "mycmd")
	otherDir := filepath.Join(dir, "other")
	if err := os.MkdirAll(mycmdDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(otherDir, 0o755); err != nil {
		t.Fatal(err)
	}

	files := map[string]string{
		filepath.Join(mycmdDir, "a.yaml"): "name: mycmd\ndescription: alpha variant\n",
		filepath.Join(mycmdDir, "b.yaml"): "name: mycmd\n",
		filepath.Join(otherDir, "a.yaml"): "name: custom\ndescription: custom desc\n",
		filepath.Join(otherDir, "b.yaml"): "description: beta desc\n",
	}
	for p, content := range files {
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	m, err := ReadSpecs(dir, "user", true)
	if err != nil {
		t.Fatalf("ReadSpecs: %v", err)
	}

	gotMycmd := make(map[string]Completer)
	for _, c := range m["mycmd"] {
		gotMycmd[c.Variant] = c
	}
	if gotMycmd["a"].Description != "alpha variant" {
		t.Fatalf("mycmd variant a description = %q, want %q", gotMycmd["a"].Description, "alpha variant")
	}
	if gotMycmd["b"].Description != "" {
		t.Fatalf("mycmd variant b leaked description %q, want empty", gotMycmd["b"].Description)
	}

	if len(m["other"]) != 1 {
		t.Fatalf("expected 1 completer under key other, got %+v", m["other"])
	}
	if m["other"][0].Variant != "b" || m["other"][0].Name != "other" || m["other"][0].Description != "beta desc" {
		t.Fatalf("unexpected other variant b: %+v", m["other"][0])
	}
}

func TestReadSpecsIgnoresYamlDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "dir.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "tool", "sub.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}

	if _, err := ReadSpecs(dir, "user", true); err != nil {
		t.Fatalf("ReadSpecs failed on .yaml directory: %v", err)
	}
}
