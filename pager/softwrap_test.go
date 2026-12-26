package pager

import "testing"

func TestSoftWrapEm(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxWidth int
		softWrap bool
		want     string
	}{
		{
			name:     "zero width does not loop",
			input:    "hello world",
			maxWidth: 0,
			softWrap: true,
			want:     "hello world\n",
		},
		{
			name:     "negative width does not loop",
			input:    "hello",
			maxWidth: -5,
			softWrap: true,
			want:     "hello\n",
		},
		{
			name:     "wraps at positive width",
			input:    "abcdefgh",
			maxWidth: 4,
			softWrap: true,
			want:     "abcd\nefgh\n",
		},
		{
			name:     "softWrap disabled",
			input:    "abcdefgh",
			maxWidth: 4,
			softWrap: false,
			want:     "abcdefgh\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := softWrapEm(tt.input, tt.maxWidth, tt.softWrap)
			if got != tt.want {
				t.Fatalf("softWrapEm(%q, %d, %v) = %q, want %q", tt.input, tt.maxWidth, tt.softWrap, got, tt.want)
			}
		})
	}
}
