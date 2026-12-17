package table

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

func TestTableSearchAndSelection(t *testing.T) {
	m := model{
		table: table.New(
			table.WithColumns([]table.Column{{Title: "City", Width: 10}, {Title: "Country", Width: 14}}),
			table.WithFocused(true),
			table.WithRows([]table.Row{
				{"Dublin", "Ireland"},
				{"London", "United Kingdom"},
				{"Edinburgh", "United Kingdom"},
				{"Cork", "Ireland"},
			}),
		),
		search: textinput.New(),
		keymap: defaultKeymap(),
	}
	press := func(k tea.Key) {
		t.Helper()
		next, _ := m.Update(tea.KeyPressMsg(k))
		m = next.(model)
	}
	press(tea.Key{Code: '/', Text: "/"})
	press(tea.Key{Code: 'k', Text: "KINGDOM"})
	if got := m.table.Cursor(); got != 1 {
		t.Fatalf("first matching row = %d, want 1", got)
	}
	press(tea.Key{Code: tea.KeyEnter})
	if m.quitting {
		t.Fatal("committing the search quit the table")
	}
	press(tea.Key{Code: 'n', Text: "n"})
	if got := m.table.Cursor(); got != 2 {
		t.Fatalf("next matching row = %d, want 2", got)
	}
	press(tea.Key{Code: 'n', Text: "n"})
	if got := m.table.Cursor(); got != 1 {
		t.Fatalf("wrapped matching row = %d, want 1", got)
	}
	press(tea.Key{Code: 'n', Mod: tea.ModShift, Text: "N"})
	if got := m.table.Cursor(); got != 2 {
		t.Fatalf("previous matching row = %d, want 2", got)
	}
	press(tea.Key{Code: '/'})
	press(tea.Key{Code: 'x', Text: "zzz"})
	if !strings.Contains(m.View().Content, "No matching rows") {
		t.Fatal("search without matches did not render feedback")
	}
	press(tea.Key{Code: tea.KeyEscape})
	if m.quitting || m.searching || m.table.Cursor() != 2 {
		t.Fatal("canceling the search did not restore the selected row")
	}
	press(tea.Key{Code: tea.KeyEnter})
	if !m.quitting || len(m.selected) != 2 || m.selected[0] != "Edinburgh" {
		t.Fatalf("selected row = %q, want Edinburgh", m.selected)
	}
}
