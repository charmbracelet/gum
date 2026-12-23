package main

import (
	"os"
	"testing"

	"github.com/alecthomas/kong"
)

func parseGum(t *testing.T, args ...string) *Gum {
	t.Helper()
	gum := &Gum{}
	parser, err := kong.New(gum, gumOptions("test")...)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.Parse(args); err != nil {
		t.Fatal(err)
	}
	return gum
}

func unsetStyleEnv(t *testing.T, keys ...string) {
	t.Helper()
	for _, key := range keys {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStyleDefaults(t *testing.T) {
	unsetStyleEnv(t, "GUM_INPUT_CURSOR_FOREGROUND", "GUM_CHOOSE_CURSOR_FOREGROUND", "FOREGROUND", "GUM_STYLE_FOREGROUND")
	if got := parseGum(t, "choose", "one").Choose.CursorStyle.Foreground; got != "212" {
		t.Fatalf("built-in cursor color = %q", got)
	}
	t.Setenv("GUM_STYLE_FOREGROUND", "42")
	if got := parseGum(t, "choose", "one").Choose.CursorStyle.Foreground; got != "42" {
		t.Errorf("choose cursor color = %q", got)
	}
	if got := parseGum(t, "input").Input.CursorStyle.Foreground; got != "42" {
		t.Errorf("input cursor color = %q", got)
	}
	if got := parseGum(t, "style", "text").Style.Style.Foreground; got != "42" {
		t.Errorf("style color = %q", got)
	}
	t.Setenv("GUM_INPUT_CURSOR_FOREGROUND", "99")
	if got := parseGum(t, "input").Input.CursorStyle.Foreground; got != "99" {
		t.Errorf("component override = %q", got)
	}
	if got := parseGum(t, "input", "--cursor.foreground=55").Input.CursorStyle.Foreground; got != "55" {
		t.Errorf("flag override = %q", got)
	}
	t.Setenv("FOREGROUND", "77")
	if got := parseGum(t, "style", "text").Style.Style.Foreground; got != "77" {
		t.Errorf("existing style override = %q", got)
	}
}

func TestStylePropertyNames(t *testing.T) {
	unsetStyleEnv(t, "GUM_INPUT_CURSOR_BORDER_FOREGROUND", "GUM_INPUT_CURSOR_BOLD", "GUM_INPUT_CURSOR_WIDTH", "GUM_INPUT_WIDTH")
	t.Setenv("GUM_STYLE_BORDER_FOREGROUND", "33")
	t.Setenv("GUM_STYLE_BOLD", "true")
	t.Setenv("GUM_STYLE_WIDTH", "12")
	input := parseGum(t, "input").Input
	if input.CursorStyle.BorderForeground != "33" || !input.CursorStyle.Bold || input.CursorStyle.Width != 12 {
		t.Errorf("unexpected cursor style: %+v", input.CursorStyle)
	}
	if input.Width != 0 {
		t.Errorf("style width changed input width to %d", input.Width)
	}
}
