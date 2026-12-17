package completer

import (
	"sort"
	"testing"
)

func TestCompletersLessAndSortByName(t *testing.T) {
	c := Completers{
		{Name: "zeta"},
		{Name: "alpha"},
		{Name: "mu"},
	}

	if c.Less(0, 1) {
		t.Fatalf("Less(%q, %q) = true, want false", c[0].Name, c[1].Name)
	}
	if !c.Less(1, 0) {
		t.Fatalf("Less(%q, %q) = false, want true", c[1].Name, c[0].Name)
	}

	sort.Sort(c)
	want := []string{"alpha", "mu", "zeta"}
	for i, name := range want {
		if c[i].Name != name {
			t.Fatalf("sorted[%d].Name = %q, want %q (full: %+v)", i, c[i].Name, name, c)
		}
	}
}
