package decode

import (
	"testing"

	"charm.land/lipgloss/v2"
)

func TestAlign(t *testing.T) {
	for name, want := range map[string]lipgloss.Position{
		"center": lipgloss.Center,
		"left":   lipgloss.Left,
		"top":    lipgloss.Top,
		"bottom": lipgloss.Bottom,
		"right":  lipgloss.Right,
	} {
		got, ok := Align[name]
		if !ok {
			t.Errorf("Align[%q] missing", name)
			continue
		}
		if got != want {
			t.Errorf("Align[%q] = %v, want %v", name, got, want)
		}
	}
	if _, ok := Align["diagonal"]; ok {
		t.Error("Align should not contain unknown key \"diagonal\"")
	}
}
