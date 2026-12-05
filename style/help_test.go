package style

import (
	"testing"

	"charm.land/bubbles/v2/help"
	"charm.land/lipgloss/v2"
)

func TestApplyHelpColorsPreservesDefaultsAndSeparators(t *testing.T) {
	m := help.New()
	defaultKeyForeground := m.Styles.ShortKey.GetForeground()
	defaultActionBackground := m.Styles.ShortDesc.GetBackground()
	defaultSeparatorForeground := m.Styles.ShortSeparator.GetForeground()

	m = ApplyHelpColors(m, HelpColors{Background: "5"}, HelpColors{Foreground: "6"})

	if got := m.Styles.ShortKey.GetForeground(); got != defaultKeyForeground {
		t.Fatalf("key foreground = %v, want default %v", got, defaultKeyForeground)
	}
	if got := m.Styles.ShortKey.GetBackground(); got != lipgloss.Color("5") {
		t.Fatalf("key background = %v, want %q", got, "5")
	}
	if got := m.Styles.ShortDesc.GetForeground(); got != lipgloss.Color("6") {
		t.Fatalf("action foreground = %v, want %q", got, "6")
	}
	if got := m.Styles.ShortDesc.GetBackground(); got != defaultActionBackground {
		t.Fatalf("action background = %v, want default %v", got, defaultActionBackground)
	}
	if got := m.Styles.ShortSeparator.GetForeground(); got != defaultSeparatorForeground {
		t.Fatalf("separator foreground = %v, want default %v", got, defaultSeparatorForeground)
	}
}
