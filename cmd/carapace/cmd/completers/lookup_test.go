package completers

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/carapace-sh/carapace-bin/pkg/completer"
	"github.com/carapace-sh/carapace-bridge/pkg/choices"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestLookupBrokenSpec(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("CARAPACE_BRIDGES", "")

	specs := filepath.Join(dir, "carapace", "specs")
	writeFile(t, filepath.Join(specs, "broken.yaml"), "name: broken\n  x: [\n")
	writeFile(t, filepath.Join(specs, "mytool.yaml"), "name: mytool\ndescription: my tool\n")
	writeFile(t, filepath.Join(specs, "git.yaml"), "name: git\ndescription: my git\n")

	for name, group := range map[string]string{
		"curl":       "common",
		"git":        "user",
		"git@common": "common",
		"mytool":     "user",
	} {
		c, err := Lookup(name)
		if err != nil {
			t.Errorf("%v: %v", name, err)
			continue
		}
		if c.Group != group {
			t.Errorf("%v: expected group %q, got %q", name, group, c.Group)
		}
	}

	if _, err := Lookup("broken"); err == nil {
		t.Error("expected error for the broken spec itself")
	}
	if _, err := Completers(choices.Choice{}, true); err == nil {
		t.Error("expected error when reading all specs")
	}
}

func TestAddBridgesDescription(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("CARAPACE_BRIDGES", "inshellisense")
	t.Setenv("PATH", dir)
	writeFile(t, filepath.Join(dir, "inshellisense"), "")
	writeFile(t, filepath.Join(dir, "inshellisense.exe"), "")
	writeFile(t, filepath.Join(dir, "carapace", "bridges-inshellisense.json"), `["first", "second"]`)
	for _, name := range []string{"first", "second"} {
		writeFile(t, filepath.Join(dir, "carapace", "specs", name+".yaml"), "name: "+name+"\ndescription: from spec\n")
	}

	for filter, expected := range map[string][2]string{
		"":      {"from spec", "from spec"},
		"first": {"from spec", ""}, // spec of `second` isn't read
	} {
		m := make(completer.CompleterMap)
		if err := AddBridges(m, choices.Choice{Name: filter}, true); err != nil {
			t.Fatal(err)
		}
		for i, name := range []string{"first", "second"} {
			if len(m[name]) != 1 {
				t.Fatalf("expected one bridge for %q, got: %v", name, m[name])
			}
			if d := m[name][0].Description; d != expected[i] {
				t.Errorf("filter %q: expected description %q for %q, got %q", filter, expected[i], name, d)
			}
		}
	}
}
