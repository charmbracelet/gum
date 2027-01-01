package style

import "testing"

func TestThreeValueSpacing(t *testing.T) {
	for _, tt := range []struct {
		name            string
		short, expanded StylesNotHidden
	}{
		{
			name:     "padding",
			short:    StylesNotHidden{Padding: "1 2 3"},
			expanded: StylesNotHidden{Padding: "1 2 3 2"},
		},
		{
			name:     "margin",
			short:    StylesNotHidden{Margin: "1 2 3"},
			expanded: StylesNotHidden{Margin: "1 2 3 2"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.short.ToLipgloss().Render("X")
			want := tt.expanded.ToLipgloss().Render("X")
			if got != want {
				t.Errorf("three-value %s rendered %q, want %q", tt.name, got, want)
			}
		})
	}
}
