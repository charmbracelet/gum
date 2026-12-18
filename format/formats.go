// nolint
package format

import (
	"bytes"
	"fmt"
	tpl "text/template"

	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
)

func code(input, language string) (string, error) {
	renderer, err := glamour.NewTermRenderer(
		glamour.WithEnvironmentConfig(),
		glamour.WithWordWrap(0),
	)
	if err != nil {
		return "", fmt.Errorf("unable to create renderer: %w", err)
	}
	output, err := renderer.Render(fmt.Sprintf("```%s\n%s\n```", language, input))
	if err != nil {
		return "", fmt.Errorf("unable to render: %w", err)
	}
	return output, nil
}

func emoji(input string) (string, error) {
	renderer, err := glamour.NewTermRenderer(
		glamour.WithEmoji(),
	)
	if err != nil {
		return "", fmt.Errorf("unable to create renderer: %w", err)
	}
	output, err := renderer.Render(input)
	if err != nil {
		return "", fmt.Errorf("unable to render: %w", err)
	}
	return output, nil
}

func markdown(input string, theme string) (string, error) {
	renderer, err := glamour.NewTermRenderer(
		glamour.WithStylePath(theme),
		glamour.WithWordWrap(0),
	)
	if err != nil {
		return "", fmt.Errorf("unable to render: %w", err)
	}
	output, err := renderer.Render(input)
	if err != nil {
		return "", fmt.Errorf("unable to render: %w", err)
	}
	return output, nil
}

func template(input string) (string, error) {
	t, err := tpl.New("tpl").Funcs(templateFuncs()).Parse(input)
	if err != nil {
		return "", fmt.Errorf("unable to parse template: %w", err)
	}

	var buf bytes.Buffer
	err = t.Execute(&buf, nil)
	return buf.String(), err
}

// templateFuncs returns a few useful template helpers for styling text.
func templateFuncs() tpl.FuncMap {
	return tpl.FuncMap{
		"Color": func(values ...any) (string, error) {
			args, err := stringArgs("Color", values, 2, 3)
			if err != nil {
				return "", err
			}
			s := lipgloss.NewStyle().Foreground(lipgloss.Color(args[0]))
			if len(args) == 3 {
				s = s.Background(lipgloss.Color(args[1]))
			}
			return s.Render(args[len(args)-1]), nil
		},
		"Foreground": func(values ...any) (string, error) {
			args, err := stringArgs("Foreground", values, 2, 2)
			if err != nil {
				return "", err
			}
			return lipgloss.NewStyle().
				Foreground(lipgloss.Color(args[0])).
				Render(args[1]), nil
		},
		"Background": func(values ...any) (string, error) {
			args, err := stringArgs("Background", values, 2, 2)
			if err != nil {
				return "", err
			}
			return lipgloss.NewStyle().
				Background(lipgloss.Color(args[0])).
				Render(args[1]), nil
		},
		"Bold":      styleFunc("Bold", func(s lipgloss.Style) lipgloss.Style { return s.Bold(true) }),
		"Faint":     styleFunc("Faint", func(s lipgloss.Style) lipgloss.Style { return s.Faint(true) }),
		"Italic":    styleFunc("Italic", func(s lipgloss.Style) lipgloss.Style { return s.Italic(true) }),
		"Underline": styleFunc("Underline", func(s lipgloss.Style) lipgloss.Style { return s.Underline(true) }),
		"Overline": func(values ...any) (string, error) {
			args, err := stringArgs("Overline", values, 1, 1)
			if err != nil {
				return "", err
			}
			// Lipgloss has no overline style, so emit the SGR sequences
			// for overlined text (53) and its reset (55) directly.
			return "\x1b[53m" + args[0] + "\x1b[55m", nil
		},
		"Blink":    styleFunc("Blink", func(s lipgloss.Style) lipgloss.Style { return s.Blink(true) }),
		"Reverse":  styleFunc("Reverse", func(s lipgloss.Style) lipgloss.Style { return s.Reverse(true) }),
		"CrossOut": styleFunc("CrossOut", func(s lipgloss.Style) lipgloss.Style { return s.Strikethrough(true) }),
	}
}

func stringArgs(name string, values []any, minArgs, maxArgs int) ([]string, error) {
	if len(values) < minArgs || len(values) > maxArgs {
		if minArgs == maxArgs {
			return nil, fmt.Errorf("%s expects %d string argument(s), got %d", name, minArgs, len(values))
		}
		return nil, fmt.Errorf("%s expects %d or %d string arguments, got %d", name, minArgs, maxArgs, len(values))
	}
	args := make([]string, len(values))
	for i, value := range values {
		arg, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("%s expects string arguments, got %T", name, value)
		}
		args[i] = arg
	}
	return args, nil
}

func styleFunc(name string, f func(lipgloss.Style) lipgloss.Style) func(...any) (string, error) {
	return func(values ...any) (string, error) {
		args, err := stringArgs(name, values, 1, 1)
		if err != nil {
			return "", err
		}
		return f(lipgloss.NewStyle()).Render(args[0]), nil
	}
}
