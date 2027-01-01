package choose

import (
	"slices"
	"testing"

	"charm.land/bubbles/v2/paginator"
	tea "charm.land/bubbletea/v2"
)

func newTestModel(items []string, limit int) model {
	height := len(items)
	pager := paginator.New()
	pager.PerPage = height
	pager.SetTotalPages(len(items))
	pager.Type = paginator.Dots
	pager.KeyMap = paginator.KeyMap{}

	km := defaultKeymap()
	if limit > 1 {
		km.Toggle.SetEnabled(true)
		// The CLI binds Ctrl+A only with --no-limit. Enable it here to
		// exercise the model's selection cap independently of that binding.
		km.ToggleAll.SetEnabled(true)
	}

	m := model{
		height:    height,
		items:     make([]item, len(items)),
		limit:     limit,
		paginator: pager,
		keymap:    km,
	}
	for i, text := range items {
		m.items[i] = item{text: text}
	}
	return m
}

func press(t *testing.T, m model, msg tea.KeyPressMsg) (model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(msg)
	updated, ok := next.(model)
	if !ok {
		t.Fatalf("Update returned %T, want choose.model", next)
	}
	return updated, cmd
}

func assertSelection(t *testing.T, m model, want []string) {
	t.Helper()
	got := make([]string, 0, len(want))
	for _, item := range m.items {
		if item.selected {
			got = append(got, item.text)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("selected items = %v, want %v", got, want)
	}
	if m.numSelected != len(got) {
		t.Fatalf("numSelected = %d, selected item count = %d", m.numSelected, len(got))
	}
	if m.limit > 0 && m.numSelected > m.limit {
		t.Fatalf("numSelected = %d exceeds limit %d", m.numSelected, m.limit)
	}
}

func TestToggleAllRespectsLimitAndClears(t *testing.T) {
	m := newTestModel([]string{"alpha", "beta", "gamma", "delta"}, 2)

	// Manually select a non-first item with the real toggle key.
	m, _ = press(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	m, _ = press(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	m, _ = press(t, m, tea.KeyPressMsg{Code: 'x', Text: "x"})
	assertSelection(t, m, []string{"gamma"})

	// Select all fills up to the limit and keeps the manual selection.
	m, _ = press(t, m, tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})
	assertSelection(t, m, []string{"alpha", "gamma"})

	// Pressing select all again at the limit clears the selection.
	m, _ = press(t, m, tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})
	assertSelection(t, m, []string{})

	// Selection can start over after clearing.
	m, _ = press(t, m, tea.KeyPressMsg{Code: 'x', Text: "x"})
	assertSelection(t, m, []string{"gamma"})
	m, _ = press(t, m, tea.KeyPressMsg{Code: 'a', Mod: tea.ModCtrl})
	assertSelection(t, m, []string{"alpha", "gamma"})
}

func TestMultiSelectSubmitPreservesSelection(t *testing.T) {
	m := newTestModel([]string{"alpha", "beta", "gamma"}, 2)

	// Pick two items manually.
	m, _ = press(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	m, _ = press(t, m, tea.KeyPressMsg{Code: 'x', Text: "x"})
	m, _ = press(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	m, _ = press(t, m, tea.KeyPressMsg{Code: 'x', Text: "x"})
	assertSelection(t, m, []string{"beta", "gamma"})

	// Toggling another item at the limit must not add it.
	m, _ = press(t, m, tea.KeyPressMsg{Code: tea.KeyDown})
	m, _ = press(t, m, tea.KeyPressMsg{Code: 'x', Text: "x"})
	assertSelection(t, m, []string{"beta", "gamma"})

	// Submitting keeps the selection intact.
	m, cmd := press(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected a quit command from submit")
	}
	if !m.submitted || !m.quitting {
		t.Fatalf("submitted = %v, quitting = %v; want both true", m.submitted, m.quitting)
	}
	assertSelection(t, m, []string{"beta", "gamma"})
}
