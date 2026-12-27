package filter

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestFilteredSelection(t *testing.T) {
	tests := []struct {
		name     string
		selected []string
		matches  []string
		want     string
		print    bool
	}{
		{
			name:     "wildcard narrowed to matching lines",
			selected: []string{"error 3", "info", "error 1"},
			matches:  []string{"error 3", "error 1"},
			want:     "error 3|error 1",
			print:    true,
		},
		{
			name:     "manual picks follow match order and skip unmarked lines",
			selected: []string{"apple", "pear", "plum"},
			matches:  []string{"plum", "pineapple", "apple"},
			want:     "plum|apple",
			print:    true,
		},
		{
			name:     "hidden picks do not fall back to an unmarked cursor",
			selected: []string{"apple"},
			matches:  []string{"plum"},
		},
		{
			name:     "no matches",
			selected: []string{"apple"},
		},
		{
			name:     "duplicate choices share a mark",
			selected: []string{"pear", "plum"},
			matches:  []string{"pear", "pear", "plum"},
			want:     "pear|plum",
			print:    true,
		},
		{
			name:     "an empty marked value still produces a line",
			selected: []string{""},
			matches:  []string{""},
			print:    true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := model{matches: matchAll(tt.matches), selected: make(map[string]struct{})}
			for _, value := range tt.selected {
				m.selected[value] = struct{}{}
			}
			original := maps.Clone(m.selected)
			opts := Options{FilterSelected: true, OutputDelimiter: "|"}
			got, printLine := opts.output(m)
			if got != tt.want || printLine != tt.print {
				t.Fatalf("output = (%q, %v), want (%q, %v)", got, printLine, tt.want, tt.print)
			}
			if !maps.Equal(m.selected, original) {
				t.Error("filtering output changed the selection")
			}
		})
	}
}

func TestFilterOutputAcrossQueries(t *testing.T) {
	lines := []string{"error 3", "info", "error 1"}
	m := model{
		matches:  exactMatches("err", lines),
		selected: map[string]struct{}{"error 3": {}, "info": {}, "error 1": {}},
	}
	opts := Options{OutputDelimiter: "\n"}
	got, ok := opts.output(m)
	values := strings.Split(got, "\n")
	slices.Sort(values)
	if !ok || !slices.Equal(values, []string{"error 1", "error 3", "info"}) {
		t.Fatalf("default output lost a selection: %q", got)
	}

	opts.FilterSelected = true
	m.matches = matchAll(lines)
	if got, ok := opts.output(m); !ok || got != strings.Join(lines, "\n") {
		t.Fatalf("clearing the query did not restore all picks: %q", got)
	}

	m.selected = nil
	m.cursor = 1
	if got, ok := opts.output(m); !ok || got != "info" {
		t.Fatalf("with no marks, want the current item, got %q", got)
	}
	m.matches = nil
	if _, ok := opts.output(m); ok {
		t.Fatal("empty results should produce no output")
	}
}
