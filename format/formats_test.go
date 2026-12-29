package format

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTemplatePlainText(t *testing.T) {
	out, err := template("hello gum")
	if err != nil {
		t.Fatalf("template returned error: %v", err)
	}
	if out != "hello gum" {
		t.Errorf("expected %q, got %q", "hello gum", out)
	}
}

func TestTemplateStyleFuncs(t *testing.T) {
	for name, in := range map[string]string{
		"bold":       `{{ Bold "hello" }}`,
		"italic":     `{{ Italic "hello" }}`,
		"underline":  `{{ Underline "hello" }}`,
		"faint":      `{{ Faint "hello" }}`,
		"blink":      `{{ Blink "hello" }}`,
		"reverse":    `{{ Reverse "hello" }}`,
		"crossout":   `{{ CrossOut "hello" }}`,
		"color":      `{{ Color "#FF0000" "hello" }}`,
		"color bg":   `{{ Color "#FF0000" "#00FF00" "hello" }}`,
		"foreground": `{{ Foreground "#FF0000" "hello" }}`,
		"background": `{{ Background "#00FF00" "hello" }}`,
	} {
		t.Run(name, func(t *testing.T) {
			out, err := template(in)
			if err != nil {
				t.Fatalf("template(%q) returned error: %v", in, err)
			}
			if got := ansi.Strip(out); got != "hello" {
				t.Errorf("template(%q) stripped = %q, want %q", in, got, "hello")
			}
		})
	}
}

func TestTemplateParseError(t *testing.T) {
	if _, err := template("{{ Bold "); err == nil {
		t.Error("expected parse error, got nil")
	} else if !strings.Contains(err.Error(), "unable to parse template") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestTemplateUnknownFunc(t *testing.T) {
	if _, err := template(`{{ Nope "hello" }}`); err == nil {
		t.Error("expected error for unknown function, got nil")
	}
}
