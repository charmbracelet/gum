package pager

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func newTestModel(content string) model {
	return model{
		viewport:            viewport.New(viewport.WithWidth(80), viewport.WithHeight(24)),
		help:                help.New(),
		content:             content,
		origContent:         content,
		showLineNumbers:     true,
		softWrap:            true,
		matchStyle:          lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true),
		matchHighlightStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("235")).Background(lipgloss.Color("225")).Bold(true),
		keymap:              defaultKeymap(),
	}
}

func sendMsg(t *testing.T, m model, msg tea.Msg) model {
	t.Helper()
	updated, _ := m.Update(msg)
	next, ok := updated.(model)
	if !ok {
		t.Fatalf("expected pager model, got %T", updated)
	}
	return next
}

func sendSearch(t *testing.T, m model, query string) model {
	t.Helper()
	m = sendMsg(t, m, tea.KeyPressMsg{Code: '/', Text: "/"})
	for _, r := range query {
		m = sendMsg(t, m, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return sendMsg(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
}

func TestDefaultKeymapDisablesMatchNavigation(t *testing.T) {
	t.Parallel()

	km := defaultKeymap()
	if km.NextMatch.Enabled() || km.PrevMatch.Enabled() {
		t.Fatal("expected match navigation bindings to start disabled before any search")
	}
}

func TestSearchEnablesMatchNavigation(t *testing.T) {
	t.Parallel()

	m := newTestModel("alpha foo\nbeta foo\ngamma foo")
	m = sendMsg(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.keymap.NextMatch.Enabled() || m.keymap.PrevMatch.Enabled() {
		t.Fatal("expected match navigation bindings to stay disabled with no active search")
	}

	m = sendSearch(t, m, "foo")
	if m.search.query == nil {
		t.Fatal("expected compiled search query after confirming search")
	}
	if m.search.matchIndex != 0 {
		t.Fatalf("expected initial match index 0, got %d", m.search.matchIndex)
	}
	if !m.keymap.NextMatch.Enabled() || !m.keymap.PrevMatch.Enabled() {
		t.Error("expected match navigation bindings to be enabled immediately after confirming search")
	}
	helpText := m.helpView()
	if !strings.Contains(helpText, "next match") || !strings.Contains(helpText, "previous match") {
		t.Errorf("expected help view to show match navigation hints, got %q", helpText)
	}

	m = sendMsg(t, m, tea.KeyPressMsg{Code: 'n', Text: "n"})
	if m.search.matchIndex != 1 {
		t.Fatalf("expected next match index 1 after pressing n, got %d", m.search.matchIndex)
	}

	m = sendMsg(t, m, tea.KeyPressMsg{Code: 'n', Text: "n"})
	if m.search.matchIndex != 2 {
		t.Fatalf("expected next match index 2 after pressing n again, got %d", m.search.matchIndex)
	}

	m = sendMsg(t, m, tea.KeyPressMsg{Code: 'N', Text: "N"})
	if m.search.matchIndex != 1 {
		t.Fatalf("expected previous match index 1 after pressing N, got %d", m.search.matchIndex)
	}

	m = sendMsg(t, m, tea.KeyPressMsg{Code: 'p', Text: "p"})
	if m.search.matchIndex != 0 {
		t.Fatalf("expected previous match index 0 after pressing p, got %d", m.search.matchIndex)
	}
}

func TestInvalidSearchDisablesMatchNavigation(t *testing.T) {
	t.Parallel()

	m := newTestModel("alpha foo\nbeta foo")
	m = sendMsg(t, m, tea.WindowSizeMsg{Width: 80, Height: 24})
	m = sendSearch(t, m, "foo")

	// Simulate an unrelated message arriving before the second search so that
	// even on unmodified main the bindings are enabled prior to the invalid query.
	m = sendMsg(t, m, tea.FocusMsg{})
	if !m.keymap.NextMatch.Enabled() || !m.keymap.PrevMatch.Enabled() {
		t.Fatal("expected match navigation bindings to be enabled for valid search")
	}

	m = sendSearch(t, m, "[")
	if m.search.query != nil {
		t.Fatal("expected nil search query for invalid regex")
	}
	if m.keymap.NextMatch.Enabled() || m.keymap.PrevMatch.Enabled() {
		t.Fatal("expected match navigation bindings to be disabled immediately after invalid search")
	}
	helpText := m.helpView()
	if strings.Contains(helpText, "next match") || strings.Contains(helpText, "previous match") {
		t.Fatalf("expected help view to hide match navigation hints, got %q", helpText)
	}
}
