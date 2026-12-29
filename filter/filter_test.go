package filter

import (
	"reflect"
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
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

func TestWindowSizeMsgFixedHeightDoesNotShrinkOnResize(t *testing.T) {
	vp := viewport.New(viewport.WithWidth(80), viewport.WithHeight(12))
	ti := textinput.New()
	m := model{
		height:    12,
		header:    "Pick an item",
		showHelp:  true,
		help:      help.New(),
		keymap:    defaultKeymap(),
		textinput: ti,
		viewport:  &vp,
		padding:   []int{1, 0, 1, 0},
	}

	tm, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
	firstHeight := tm.(model).viewport.Height()
	if firstHeight <= 0 {
		t.Fatalf("expected positive viewport height after first WindowSizeMsg, got %d", firstHeight)
	}

	for i := 0; i < 5; i++ {
		tm, _ = tm.(model).Update(tea.WindowSizeMsg{Width: 80 + i, Height: 40})
		got := tm.(model).viewport.Height()
		if got != firstHeight {
			t.Fatalf("resize %d: viewport height changed from %d to %d", i+1, firstHeight, got)
		}
	}

	// Shrinking the terminal below m.height clamps to the smaller terminal height,
	// and growing back restores firstHeight.
	tm, _ = tm.(model).Update(tea.WindowSizeMsg{Width: 80, Height: 8})
	smallHeight := tm.(model).viewport.Height()
	if smallHeight >= firstHeight {
		t.Fatalf("expected smaller viewport height when terminal shrinks, got %d (first %d)", smallHeight, firstHeight)
	}

	tm, _ = tm.(model).Update(tea.WindowSizeMsg{Width: 80, Height: 40})
	if got := tm.(model).viewport.Height(); got != firstHeight {
		t.Fatalf("expected viewport height to restore to %d after terminal grows back, got %d", firstHeight, got)
	}
}
