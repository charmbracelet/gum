package style

import (
	"charm.land/bubbles/v2/help"
	"charm.land/lipgloss/v2"
)

// HelpColors customizes the foreground and background of one part of help text.
type HelpColors struct {
	Foreground string `help:"Foreground Color" group:"Style Flags" env:"FOREGROUND"`
	Background string `help:"Background Color" group:"Style Flags" env:"BACKGROUND"`
}

// ApplyHelpColors applies optional key and action colors to a help model.
func ApplyHelpColors(m help.Model, key, action HelpColors) help.Model {
	apply := func(s lipgloss.Style, c HelpColors) lipgloss.Style {
		if c.Foreground != "" {
			s = s.Foreground(lipgloss.Color(c.Foreground))
		}
		if c.Background != "" {
			s = s.Background(lipgloss.Color(c.Background))
		}
		return s
	}

	m.Styles.ShortKey = apply(m.Styles.ShortKey, key)
	m.Styles.FullKey = apply(m.Styles.FullKey, key)
	m.Styles.ShortDesc = apply(m.Styles.ShortDesc, action)
	m.Styles.FullDesc = apply(m.Styles.FullDesc, action)
	return m
}
