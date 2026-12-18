package number

import (
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/carapace-sh/carapace"
)

func TestActionSemanticVersionsNoMutateAndPrefix(t *testing.T) {
	t.Run("does not mutate input or change across invocations", func(t *testing.T) {
		input := []string{"1.2.3", "0.9.0"}
		action := ActionSemanticVersions(input...)

		for i := 0; i < 2; i++ {
			raw, err := json.Marshal(action.Invoke(carapace.NewContext()))
			if err != nil {
				t.Fatal(err)
			}
			out := string(raw)
			for _, want := range []string{`"2.0.0"`, `"1.3.0"`, `"1.2.4"`} {
				if !strings.Contains(out, want) {
					t.Fatalf("invocation %d: expected %s in %s", i, want, out)
				}
			}
			if strings.Contains(out, `"v2.0.0"`) {
				t.Fatalf("invocation %d: unexpected v prefix in %s", i, out)
			}
		}
		if !slices.Equal(input, []string{"1.2.3", "0.9.0"}) {
			t.Fatalf("input slice mutated: %v", input)
		}
	})

	t.Run("concurrent invocations are race-free", func(t *testing.T) {
		action := ActionSemanticVersions("1.2.3", "0.9.0")
		var wg sync.WaitGroup
		for i := 0; i < 4; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < 25; j++ {
					_ = action.Invoke(carapace.NewContext())
				}
			}()
		}
		wg.Wait()
	})

	t.Run("preserves omitted v prefix for non-canonical semver", func(t *testing.T) {
		for _, tc := range []struct {
			in   string
			want []string
		}{
			{in: "1.2", want: []string{`"2.0.0"`, `"1.3.0"`, `"1.2.1"`}},
			{in: "1.2.3+build.1", want: []string{`"2.0.0"`, `"1.3.0"`, `"1.2.4"`}},
		} {
			raw, err := json.Marshal(ActionSemanticVersions(tc.in).Invoke(carapace.NewContext()))
			if err != nil {
				t.Fatal(err)
			}
			out := string(raw)
			for _, want := range tc.want {
				if !strings.Contains(out, want) {
					t.Fatalf("input %q: expected %s in %s", tc.in, want, out)
				}
			}
			if strings.Contains(out, `"v2.0.0"`) {
				t.Fatalf("input %q: unexpected v prefix in %s", tc.in, out)
			}
		}
	})

	t.Run("reports original invalid version", func(t *testing.T) {
		raw, err := json.Marshal(ActionSemanticVersions("not-a-version").Invoke(carapace.NewContext()))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), `invalid version \"not-a-version\"`) {
			t.Fatalf("expected original invalid version in %s", string(raw))
		}
	})
}
