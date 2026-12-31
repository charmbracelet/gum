package format

import "testing"

func TestTemplateFuncsEmptyArgs(t *testing.T) {
	cases := []string{
		"{{ Color }}",
		"{{ Foreground }}",
		"{{ Background }}",
		"{{ Bold }}",
		"{{ Italic }}",
		"{{ Underline }}",
	}
	for _, tc := range cases {
		got, err := template(tc)
		if err != nil {
			t.Errorf("template(%q) returned unexpected error: %v", tc, err)
		}
		if got != "" {
			t.Errorf("template(%q) = %q, want empty string", tc, got)
		}
	}
}
