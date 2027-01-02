package completer

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func writeSpecs(t *testing.T, specs map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range specs {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestReadSpecsName(t *testing.T) {
	dir := writeSpecs(t, map[string]string{
		"tool.yaml":         "name: tool [flags]\ndescription: a tool\n",
		"tool/variant.yaml": "name: tool\ndescription: a variant\n",
		"tools.yaml":        "name: tools\n",
		"broken.yaml":       "name: broken\n  x: [\n",
		"other/broken.yaml": "name: other\n  x: [\n",
		"mismatch.yaml":     "name: different\n",
	})
	// reading a directory as file fails, so this errors as soon as it is accessed
	if err := os.Mkdir(filepath.Join(dir, "unreadable.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}

	m, err := ReadSpecs(dir, "user", "tool", true)
	if err != nil {
		t.Fatal(err)
	}
	if names := slices.Collect(maps.Keys(m)); !slices.Equal(names, []string{"tool"}) {
		t.Fatalf("expected only %q, got: %q", "tool", names)
	}
	descriptions := make(map[string]string)
	for _, c := range m["tool"] {
		descriptions[c.Variant] = c.Description
	}
	if expected := map[string]string{"": "a tool", "variant": "a variant"}; !maps.Equal(descriptions, expected) {
		t.Errorf("expected %v, got: %v", expected, descriptions)
	}

	for _, name := range []string{"broken", "other", "mismatch", "unreadable"} {
		if _, err := ReadSpecs(dir, "user", name, true); err == nil {
			t.Errorf("expected error for %q", name)
		}
	}

	if m, err := ReadSpecs(dir, "user", "missing", true); err != nil || len(m) != 0 {
		t.Errorf("expected no specs for missing name, got: %v, %v", m, err)
	}

	if _, err := ReadSpecs(dir, "user", "", true); err == nil {
		t.Error("expected error when reading all specs")
	}
}

func TestReadSpecsAll(t *testing.T) {
	dir := writeSpecs(t, map[string]string{
		"one.yaml":         "name: one\n",
		"two.yaml":         "name: two\n",
		"three/other.yaml": "name: three\n",
		"ignored.yml":      "name: ignored\n",
	})

	for _, parse := range []bool{true, false} {
		m, err := ReadSpecs(dir, "user", "", parse)
		if err != nil {
			t.Fatal(err)
		}
		if names := slices.Sorted(maps.Keys(m)); !slices.Equal(names, []string{"one", "three", "two"}) {
			t.Errorf("unexpected names (parse=%v): %q", parse, names)
		}
	}
}
