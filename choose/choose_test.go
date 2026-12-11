package choose

import (
	"testing"

	"charm.land/bubbles/v2/paginator"
	tea "charm.land/bubbletea/v2"
)

func TestSpaceTogglesChoice(t *testing.T) {
	keys := defaultKeymap()
	keys.Toggle.SetEnabled(true)
	m := model{
		items:     []item{{text: "alpha"}, {text: "beta"}},
		limit:     2,
		paginator: paginator.New(),
		keymap:    keys,
	}
	space := tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}

	selected, _ := m.Update(space)
	m = selected.(model)
	if !m.items[0].selected || m.numSelected != 1 {
		t.Fatalf("Space should select the current item, got selected=%t, count=%d", m.items[0].selected, m.numSelected)
	}
	deselected, _ := m.Update(space)
	m = deselected.(model)
	if m.items[0].selected || m.numSelected != 0 {
		t.Fatalf("Space should deselect the current item, got selected=%t, count=%d", m.items[0].selected, m.numSelected)
	}
}
