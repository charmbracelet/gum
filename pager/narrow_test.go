package pager

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestSoftWrapRecoversAfterNarrowResize(t *testing.T) {
	const content = "the original content is still here"
	for _, width := range []int{10, 11} {
		m := model{
			content:         content,
			viewport:        viewport.New(),
			help:            help.New(),
			keymap:          defaultKeymap(),
			showLineNumbers: true,
			softWrap:        true,
		}
		m.viewport.Style = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)

		m.processText(tea.WindowSizeMsg{Width: width, Height: 10})
		if strings.Contains(m.viewport.View(), content) {
			t.Fatalf("width %d: content rendered without available text columns", width)
		}
		if m.content != content {
			t.Fatalf("width %d: source content was altered", width)
		}
		m.processText(tea.WindowSizeMsg{Width: 80, Height: 10})
		if !strings.Contains(m.viewport.View(), content) {
			t.Fatalf("width %d: content was not restored after widening", width)
		}
	}
}

func TestSoftWrapSearchWithNoTextColumns(t *testing.T) {
	for _, width := range []int{-1, 0} {
		if got := softWrapEm("search result", width, true); got != "" {
			t.Fatalf("width %d: got %q, want no rendered text", width, got)
		}
	}
}
