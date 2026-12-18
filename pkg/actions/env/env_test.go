package env

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace"
)

func TestKnownVariables(t *testing.T) {
	for k, v := range knownVariables.get() {
		for name := range v.VariableCompletion {
			if _, ok := v.Variables[name]; !ok {
				t.Errorf("variables %#v is unknown in %#v", name, k)
			}
		}
	}
}

func TestActionValuesCustomVariablesRace(t *testing.T) {
	cfgDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgDir)

	varsDir := filepath.Join(cfgDir, "carapace", "variables")
	if err := os.MkdirAll(varsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	specA := "variables:\n  TEST_CUSTOM_VAR: custom var A\ncompletion:\n  variable:\n    TEST_CUSTOM_VAR:\n      - alpha\n"
	specB := "variables:\n  TEST_CUSTOM_VAR: custom var B\ncompletion:\n  variable:\n    TEST_CUSTOM_VAR:\n      - beta\n"
	if err := os.WriteFile(filepath.Join(varsDir, "a.yaml"), []byte(specA), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(varsDir, "b.yaml"), []byte(specB), 0o644); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 10; i++ {
		invoked := ActionValues("TEST_CUSTOM_VAR").Invoke(carapace.NewContext())
		raw, err := json.Marshal(invoked)
		if err != nil {
			t.Fatal(err)
		}
		out := string(raw)
		if !strings.Contains(out, `"alpha"`) || !strings.Contains(out, `"beta"`) {
			t.Fatalf("iteration %d: expected both alpha and beta in %s", i, out)
		}
	}
}
