package snippet

import (
	"os/exec"
	"strings"
	"testing"
)

func TestZshQuotesWordsBeforeXargs(t *testing.T) {
	snippet := Zsh([]string{"hx"})

	for _, expected := range []string{
		"local raw_compline=${words[@]:0:$CURRENT}",
		`local compline=${(j: :)${(qq)${words[@]:0:$((CURRENT-1))}}}" ${words[-1]}"`,
		`declare -x CARAPACE_COMPLINE="${raw_compline}"`,
	} {
		if !strings.Contains(snippet, expected) {
			t.Fatalf("zsh snippet missing %q", expected)
		}
	}
}

func TestZshQuotedComplineKeepsInterpolationArgument(t *testing.T) {
	if _, err := exec.LookPath("zsh"); err != nil {
		t.Skip("zsh not available")
	}

	// unquoted interpolation is a single word in zsh's words array and must
	// survive xargs as one argument after previous words were quoted
	output, err := exec.Command("zsh", "-fc", `
words=(hx --working-dir '$(git rev-parse --show-toplevel)' --)
CURRENT=4
compline=${(j: :)${(qq)${words[@]:0:$((CURRENT-1))}}}" ${words[-1]}"
print -r -- "${compline}''" | xargs -n1 printf '<%s>\n'
`).CombinedOutput()
	if err != nil {
		t.Fatalf("zsh command failed: %v\n%s", err, output)
	}

	expected := "<hx>\n<--working-dir>\n<$(git rev-parse --show-toplevel)>\n<-->\n"
	if string(output) != expected {
		t.Fatalf("unexpected xargs output\nactual:\n%sexpected:\n%s", output, expected)
	}
}

func TestZshQuotedComplineKeepsBacktickArgument(t *testing.T) {
	if _, err := exec.LookPath("zsh"); err != nil {
		t.Skip("zsh not available")
	}

	output, err := exec.Command("zsh", "-fc", `
words=(hx --working-dir '`+"`"+`git rev-parse --show-toplevel`+"`"+`' --)
CURRENT=4
compline=${(j: :)${(qq)${words[@]:0:$((CURRENT-1))}}}" ${words[-1]}"
print -r -- "${compline}''" | xargs -n1 printf '<%s>\n'
`).CombinedOutput()
	if err != nil {
		t.Fatalf("zsh command failed: %v\n%s", err, output)
	}

	expected := "<hx>\n<--working-dir>\n<`git rev-parse --show-toplevel`>\n<-->\n"
	if string(output) != expected {
		t.Fatalf("unexpected xargs output\nactual:\n%sexpected:\n%s", output, expected)
	}
}

func TestZshLeavesCurrentWordUnquoted(t *testing.T) {
	if _, err := exec.LookPath("zsh"); err != nil {
		t.Skip("zsh not available")
	}

	// the current word stays raw so the snippet's quote-closing retry suffixes
	// extend it; xargs then strips the quotes like on master
	output, err := exec.Command("zsh", "-fc", `
words=(hx --flag '"part')
CURRENT=3
compline=${(j: :)${(qq)${words[@]:0:$((CURRENT-1))}}}" ${words[-1]}"
print -r -- "${compline}\"" | xargs -n1 printf '<%s>\n'
`).CombinedOutput()
	if err != nil {
		t.Fatalf("zsh command failed: %v\n%s", err, output)
	}

	expected := "<hx>\n<--flag>\n<part>\n"
	if string(output) != expected {
		t.Fatalf("unexpected xargs output\nactual:\n%sexpected:\n%s", output, expected)
	}
}
