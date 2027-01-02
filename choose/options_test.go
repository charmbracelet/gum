package choose

import (
	"slices"
	"strings"
	"testing"

	"github.com/alecthomas/kong"
)

var styleDefaults = kong.Vars{
	"defaultAlign":            "left",
	"defaultBackground":       "",
	"defaultBold":             "false",
	"defaultBorder":           "none",
	"defaultBorderBackground": "",
	"defaultBorderForeground": "",
	"defaultFaint":            "false",
	"defaultForeground":       "",
	"defaultHeight":           "0",
	"defaultItalic":           "false",
	"defaultMargin":           "0 0",
	"defaultPadding":          "0 0",
	"defaultStrikethrough":    "false",
	"defaultUnderline":        "false",
	"defaultWidth":            "0",
}

func TestSelected(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		env  string
		want []string
	}{
		{
			name: "comma by default",
			args: []string{"--selected", "one,two", "--selected", "three"},
			want: []string{"one", "two", "three"},
		},
		{
			name: "escaped comma",
			args: []string{"--selected", `Deborah\, Eve & Fred,another`},
			want: []string{"Deborah, Eve & Fred", "another"},
		},
		{
			name: "empty selected value",
			args: []string{"--selected", ""},
		},
		{
			name: "custom delimiter before selected",
			args: []string{"--selected-delimiter", "|", "--selected", "Deborah, Eve & Fred|another"},
			want: []string{"Deborah, Eve & Fred", "another"},
		},
		{
			name: "custom delimiter after repeated selected",
			args: []string{"--selected", "one,two|three", "--selected", `four\|five`, "--selected-delimiter", "|"},
			want: []string{"one,two", "three", "four|five"},
		},
		{
			name: "unicode delimiter with environment selection",
			args: []string{"--selected-delimiter", "§"},
			env:  "one,two§three",
			want: []string{"one,two", "three"},
		},
		{
			name: "CLI overrides environment selection",
			args: []string{"--selected-delimiter", "|", "--selected", "one,two|three"},
			env:  "ignored",
			want: []string{"one,two", "three"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GUM_CHOOSE_SELECTED", tc.env)

			var cli struct {
				Choose Options `cmd:""`
			}
			parser, err := kong.New(&cli, styleDefaults)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := parser.Parse(append([]string{"choose"}, tc.args...)); err != nil {
				t.Fatal(err)
			}
			if got := cli.Choose.Selected; !slices.Equal(got, tc.want) {
				t.Errorf("selected = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestInvalidSelectedDelimiter(t *testing.T) {
	for _, delimiter := range []string{"", "ab", `\`} {
		var options Options
		parser, err := kong.New(&options, styleDefaults)
		if err != nil {
			t.Fatal(err)
		}
		_, err = parser.Parse([]string{"--selected-delimiter", delimiter})
		if err == nil || !strings.Contains(err.Error(), "--selected-delimiter must be a single character other than backslash") {
			t.Errorf("delimiter %q: expected validation error, got %v", delimiter, err)
		}
	}
}
