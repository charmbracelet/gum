package table

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"testing"
)

func TestWriteSelection(t *testing.T) {
	for _, tc := range []struct {
		name   string
		column int
		want   string
	}{
		{"row", 0, "one,\"two,three\"\n"},
		{"column", 2, "\"two,three\"\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := Options{ReturnColumn: tc.column}
			row := []string{"one", "two,three"}
			var out bytes.Buffer
			if err := opts.writeSelection(csv.NewWriter(&out), row); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}

			// The short record fits in the CSV buffer, so only Flush sees the closed pipe.
			r, w := io.Pipe()
			defer w.Close()
			r.Close()
			if err := opts.writeSelection(csv.NewWriter(w), row); !errors.Is(err, io.ErrClosedPipe) {
				t.Fatalf("got %v, want %v", err, io.ErrClosedPipe)
			}
		})
	}
}
