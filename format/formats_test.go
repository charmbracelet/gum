package format

import (
	"strings"
	"testing"
)

func TestTemplateOverline(t *testing.T) {
	out, err := template(`{{ Overline "hi" }}`)
	if err != nil {
		t.Fatal(err)
	}
	if out != "\x1b[53mhi\x1b[55m" {
		t.Errorf("expected overlined text, got %q", out)
	}
}

func TestTemplateValidHelpers(t *testing.T) {
	for _, input := range []string{
		`{{ Bold "hi" }}`,
		`{{ Color "99" "hi" }}`,
		`{{ Color "99" "0" "hi" }}`,
		`{{ Foreground "99" "hi" }}`,
		`{{ Background "0" "hi" }}`,
	} {
		out, err := template(input)
		if err != nil {
			t.Errorf("%s: %v", input, err)
		}
		if !strings.Contains(out, "hi") {
			t.Errorf("%s: expected output to contain the text, got %q", input, out)
		}
	}
}

func TestTemplateInvalidHelpers(t *testing.T) {
	for _, input := range []string{
		`{{ Bold }}`,
		`{{ Bold "a" "b" }}`,
		`{{ Bold 1 }}`,
		`{{ Color }}`,
		`{{ Color "hi" }}`,
		`{{ Color "1" "2" "3" "4" }}`,
		`{{ Color 1 2 }}`,
		`{{ Foreground "99" }}`,
		`{{ Background "0" "a" "b" }}`,
		`{{ Overline }}`,
	} {
		if _, err := template(input); err == nil {
			t.Errorf("%s: expected an error", input)
		} else if strings.Contains(err.Error(), "runtime error") ||
			strings.Contains(err.Error(), "interface conversion") {
			t.Errorf("%s: error should explain the arguments, got %v", input, err)
		}
	}
}
