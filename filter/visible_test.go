package filter

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func newFilterModel(n, height int, reverse bool) model {
	v := viewport.New(viewport.WithWidth(40), viewport.WithHeight(height))
	m := model{
		viewport:  &v,
		textinput: textinput.New(),
		keymap:    defaultKeymap(),
		choices:   make(map[string]string, n),
		reverse:   reverse,
		indicator: ">",
		padding:   []int{0, 0, 0, 0},
		strict:    true,
	}
	for i := range n {
		name := fmt.Sprintf("item-%05d", i)
		m.choices[name] = name
		m.filteringChoices = append(m.filteringChoices, name)
	}
	m.matches = matchAll(m.filteringChoices)
	return m
}

func TestFilterScroll(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		t.Run(fmt.Sprintf("reverse=%t", reverse), func(t *testing.T) {
			m := newFilterModel(7, 3, reverse)
			check := func(want string) {
				t.Helper()
				_ = m.View()
				got := strings.Fields(ansi.Strip(m.viewport.View()))
				if strings.Join(got, " ") != want {
					t.Fatalf("got %q, want %q", got, want)
				}
			}
			_ = m.View()
			next, _ := m.Update(tea.WindowSizeMsg{Width: 40, Height: 4})
			m = next.(model)
			if reverse {
				check("item-00002 item-00001 > item-00000")
				m.CursorDown()
				check("> item-00006 item-00005 item-00004")
				m.CursorUp()
				check("item-00002 item-00001 > item-00000")
			} else {
				check("> item-00000 item-00001 item-00002")
				m.CursorUp()
				check("item-00004 item-00005 > item-00006")
				m.CursorDown()
				check("> item-00000 item-00001 item-00002")
			}
			for _, key := range []rune{tea.KeyEnd, tea.KeyHome} {
				next, _ := m.Update(tea.KeyPressMsg{Code: key})
				m = next.(model)
				if !strings.Contains(ansi.Strip(m.View().Content), "> "+m.matches[m.cursor].Str) {
					t.Errorf("cursor invisible after %v", tea.KeyPressMsg{Code: key})
				}
			}
		})
	}
}

func TestFilterWindowAfterResizeAndSearch(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		t.Run(fmt.Sprintf("reverse=%t", reverse), func(t *testing.T) {
			m := newFilterModel(30, 5, reverse)
			m.cursor = 18
			check := func(msg tea.Msg, want string) {
				t.Helper()
				next, _ := m.Update(msg)
				m = next.(model)
				got := ansi.Strip(m.View().Content)
				if !strings.Contains(got, "> "+want) {
					t.Fatalf("expected selected %q in %q", want, got)
				}
			}
			check(tea.WindowSizeMsg{Width: 40, Height: 3}, "item-00018")
			check(tea.WindowSizeMsg{Width: 40, Height: 9}, "item-00018")
			m.textinput.Focus()
			check(tea.KeyPressMsg{Code: '9', Text: "9"}, "item-00029")
			next, _ := m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
			m = next.(model)
			if got := m.View().Content; strings.Contains(got, "item-") {
				t.Fatalf("stale results for empty match set: %q", got)
			}
			check(tea.KeyPressMsg{Code: tea.KeyBackspace}, "item-00009")
		})
	}
}

func TestFilterMultilineChoice(t *testing.T) {
	m := newFilterModel(5, 3, false)
	m.multiline = true
	m.choices["item-00000"] = "first\nsecond"
	m.CursorDown()
	_ = m.View()
	if got := m.viewport.View(); !strings.Contains(got, "second") || !strings.Contains(got, "> item-00001") {
		t.Fatalf("unexpected multiline choice: %q", got)
	}
	m.CursorDown()
	m.CursorDown()
	_ = m.View()
	got := strings.Join(strings.Fields(ansi.Strip(m.viewport.View())), " ")
	if got != "item-00001 item-00002 > item-00003" {
		t.Fatalf("unexpected clipped rows: %q", got)
	}
}
