package style

import (
	"io"
	"os"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestRun(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	stdout, err := os.CreateTemp(t.TempDir(), "style-stdout-*")
	if err != nil {
		t.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = stdout
	defer func() {
		os.Stdout = oldStdout
	}()

	tests := []struct {
		name  string
		text  []string
		style StylesNotHidden
		stdin string
		trim  bool
		want  string
	}{
		{
			name: "default text",
			text: []string{"plain text"},
			want: "plain text",
		},
		{
			name: "multiple text arguments",
			text: []string{"first", "second"},
			want: "first \nsecond",
		},
		{
			name:  "stdin input",
			stdin: "  from stdin\nsecond line  ",
			want:  "from stdin \nsecond line",
		},
		{
			name: "normal border",
			text: []string{"boxed"},
			style: StylesNotHidden{
				Border: "normal",
			},
			want: StylesNotHidden{Border: "normal"}.ToLipgloss().Render("boxed"),
		},
		{
			name: "rounded border",
			text: []string{"boxed"},
			style: StylesNotHidden{
				Border: "rounded",
			},
			want: StylesNotHidden{Border: "rounded"}.ToLipgloss().Render("boxed"),
		},
		{
			name: "padding and margin",
			text: []string{"spaced"},
			style: StylesNotHidden{
				Padding: "1 2",
				Margin:  "1",
			},
			want: StylesNotHidden{Padding: "1 2", Margin: "1"}.ToLipgloss().Render("spaced"),
		},
		{
			name: "center alignment",
			text: []string{"x"},
			style: StylesNotHidden{
				Align: "center",
				Width: 5,
			},
			want: StylesNotHidden{Align: "center", Width: 5}.ToLipgloss().Render("x"),
		},
		{
			name: "trim every line",
			text: []string{"  first  \n  second  "},
			trim: true,
			want: "first \nsecond",
		},
	}

	want := make([]string, 0, len(tests))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.stdin != "" {
				input, err := os.CreateTemp(t.TempDir(), "style-stdin-*")
				if err != nil {
					t.Fatal(err)
				}
				defer input.Close()
				if _, err := input.WriteString(tt.stdin); err != nil {
					t.Fatal(err)
				}
				if _, err := input.Seek(0, io.SeekStart); err != nil {
					t.Fatal(err)
				}
				oldStdin := os.Stdin
				os.Stdin = input
				defer func() {
					os.Stdin = oldStdin
				}()
			}

			if err := (Options{
				Text:  tt.text,
				Trim:  tt.trim,
				Style: tt.style,
			}).Run(); err != nil {
				t.Fatal(err)
			}
			want = append(want, tt.want+"\n")
		})
	}

	os.Stdout = oldStdout
	if err := stdout.Sync(); err != nil {
		t.Fatal(err)
	}
	if _, err := stdout.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(stdout)
	if err != nil {
		t.Fatal(err)
	}
	if expected := strings.Join(want, ""); string(got) != expected {
		t.Errorf("expected %q, got %q", expected, string(got))
	}
	if err := stdout.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestStyleFormatting(t *testing.T) {
	tests := []struct {
		name  string
		style StylesNotHidden
		want  lipgloss.Style
	}{
		{
			name: "double border",
			style: StylesNotHidden{
				Border: "double",
			},
			want: lipgloss.NewStyle().Border(lipgloss.DoubleBorder()),
		},
		{
			name: "padding and margin",
			style: StylesNotHidden{
				Padding: "1 2",
				Margin:  "3 4",
			},
			want: lipgloss.NewStyle().Padding(1, 2).Margin(3, 4),
		},
		{
			name: "right alignment",
			style: StylesNotHidden{
				Align: "right",
				Width: 8,
			},
			want: lipgloss.NewStyle().Align(lipgloss.Right).Width(8),
		},
		{
			name: "bold italic and strikethrough",
			style: StylesNotHidden{
				Bold:          true,
				Italic:        true,
				Strikethrough: true,
			},
			want: lipgloss.NewStyle().Bold(true).Italic(true).Strikethrough(true),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const text = "styled"
			got := tt.style.ToLipgloss().Render(text)
			want := tt.want.Render(text)
			if got != want {
				t.Errorf("expected %q, got %q", want, got)
			}
		})
	}
}

func TestRunWithoutInput(t *testing.T) {
	input, err := os.CreateTemp(t.TempDir(), "style-stdin-*")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()

	oldStdin := os.Stdin
	os.Stdin = input
	defer func() {
		os.Stdin = oldStdin
	}()

	err = (Options{}).Run()
	if err == nil || err.Error() != "no input provided, see `gum style --help`" {
		t.Errorf("expected no-input error, got %v", err)
	}
}
