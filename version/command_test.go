package version

import (
	"strings"
	"testing"

	"github.com/alecthomas/kong"
)

func TestVersionConstraint(t *testing.T) {
	tests := []struct {
		name       string
		constraint string
		wantErr    string
	}{
		{name: "supported", constraint: ">= 2.0.0, < 3.0.0"},
		{name: "unsupported", constraint: ">= 3.0.0", wantErr: `gum version "2.1.0" is not within given range ">= 3.0.0"`},
		{name: "invalid", constraint: "banana", wantErr: "could not parse range banana:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cli struct {
				VersionCheck Options `cmd:""`
			}
			parser, err := kong.New(&cli, kong.Vars{"versionNumber": "2.1.0"})
			if err != nil {
				t.Fatal(err)
			}
			ctx, err := parser.Parse([]string{"version-check", tt.constraint})
			if err != nil {
				t.Fatal(err)
			}
			err = ctx.Run()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else if err == nil || !strings.HasPrefix(err.Error(), tt.wantErr) {
				t.Fatalf("got error %v, want prefix %q", err, tt.wantErr)
			}
		})
	}
}
