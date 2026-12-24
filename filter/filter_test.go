package filter

import (
	"reflect"
	"strings"
	"testing"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"
)

func TestMatchedRanges(t *testing.T) {
	for name, tt := range map[string]struct {
		in  []int
		out [][2]int
	}{
		"empty": {
			in:  []int{},
			out: [][2]int{},
		},
		"one char": {
			in:  []int{1},
			out: [][2]int{{1, 1}},
		},
		"2 char range": {
			in:  []int{1, 2},
			out: [][2]int{{1, 2}},
		},
		"multiple char range": {
			in:  []int{1, 2, 3, 4, 5, 6},
			out: [][2]int{{1, 6}},
		},
		"multiple char ranges": {
			in:  []int{1, 2, 3, 5, 6, 10, 11, 12, 13, 23, 24, 40, 42, 43, 45, 52},
			out: [][2]int{{1, 3}, {5, 6}, {10, 13}, {23, 24}, {40, 40}, {42, 43}, {45, 45}, {52, 52}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			match := matchedRanges(tt.in)
			if !reflect.DeepEqual(match, tt.out) {
				t.Errorf("expected %v, got %v", tt.out, match)
			}
		})
	}
}

func TestByteToChar(t *testing.T) {
	stStr := "\x1b[90m\ue615\x1b[39m \x1b[3m\x1b[32mDow\x1b[0m\x1b[90m\x1b[39m\x1b[3wnloads"
	str := " Downloads"
	rng := [2]int{4, 7}
	expect := "Dow"

	if got := str[rng[0]:rng[1]]; got != expect {
		t.Errorf("expected %q, got %q", expect, got)
	}

	start, stop := bytePosToVisibleCharPos(str, rng)
	if got := ansi.Strip(ansi.Cut(stStr, start, stop)); got != expect {
		t.Errorf("expected %+q, got %+q", expect, got)
	}
}

func TestHighlightWideCharacters(t *testing.T) {
	const choice = "a 世界 🍓 b"
	matchStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("212"))

	for _, query := range []string{"a", "世", "界", "🍓", "b"} {
		for name, matches := range map[string][]fuzzy.Match{
			"fuzzy": fuzzy.Find(query, []string{choice}),
			"exact": exactMatches(query, []string{choice}),
		} {
			t.Run(name+"/"+query, func(t *testing.T) {
				vp := viewport.New(viewport.WithWidth(40), viewport.WithHeight(1))
				m := model{
					textinput:  textinput.New(),
					viewport:   &vp,
					choices:    map[string]string{choice: choice},
					matches:    matches,
					matchStyle: matchStyle,
					height:     1,
					padding:    []int{0, 0, 0, 0},
				}

				want := strings.Replace(choice, query, matchStyle.Render(query), 1)
				if got := m.View().Content; !strings.Contains(got, want) {
					t.Errorf("expected %q in %q", want, got)
				}
			})
		}
	}
}
