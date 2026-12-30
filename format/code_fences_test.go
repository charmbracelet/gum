package format

import (
	"strings"
	"testing"
)

func TestCodePreservesNestedFences(t *testing.T) {
	t.Setenv("GLAMOUR_STYLE", "notty")
	for _, fence := range []string{"```", "`````"} {
		t.Run(fence, func(t *testing.T) {
			input := fence + "go\nfmt.Println(42)\n" + fence + "\n- a literal list item"
			output, err := code(input, "text")
			if err != nil {
				t.Fatal(err)
			}
			// Ignore the terminal renderer's margins, but preserve line boundaries.
			lines := strings.Split(strings.TrimSpace(output), "\n")
			for i, line := range lines {
				lines[i] = strings.TrimSpace(line)
			}
			if got := strings.Join(lines, "\n"); got != input {
				t.Errorf("rendered code changed the source: got %q, want %q", got, input)
			}
		})
	}
}
