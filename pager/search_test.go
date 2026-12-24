package pager

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestSearchAlternation(t *testing.T) {
	const content = "apple\nbanana\ncherry"

	for _, tt := range []struct {
		query   string
		matches []string
	}{
		{query: "apple|cherry", matches: []string{"apple", "cherry"}},
		{query: "b|c", matches: []string{"b", "c"}},
	} {
		t.Run(tt.query, func(t *testing.T) {
			m := model{
				content:             content,
				origContent:         content,
				viewport:            viewport.New(),
				maxWidth:            80,
				matchStyle:          lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true),
				matchHighlightStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("235")).Background(lipgloss.Color("225")).Bold(true),
			}
			m.search.Begin()
			m.search.input.SetValue(tt.query)
			m.search.Execute(&m)

			assertCurrent := func(want string) {
				t.Helper()
				if got := m.search.matchLipglossStr; got != m.matchHighlightStyle.Render(want) {
					t.Fatalf("current match = %q, want %q", got, want)
				}
				if n := strings.Count(m.content, m.search.matchLipglossStr); n != 1 {
					t.Fatalf("current match highlighted %d times in %q, want 1", n, m.content)
				}
				if got := ansi.Strip(m.content); got != content {
					t.Fatalf("search changed the text to %q, want %q", got, content)
				}
			}

			for _, want := range tt.matches {
				m.search.NextMatch(&m)
				assertCurrent(want)
			}
			m.search.PrevMatch(&m)
			assertCurrent(tt.matches[0])
		})
	}
}
