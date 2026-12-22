package stdin

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type failingRead struct {
	err error
}

func (r *failingRead) Read(_ []byte) (int, error) {
	if r.err == nil {
		return 0, io.EOF
	}
	err := r.err
	r.err = nil
	return 0, err
}

func TestReadReturnsInputError(t *testing.T) {
	wantErr := errors.New("input read failed")
	reader := io.MultiReader(strings.NewReader("partial"), &failingRead{err: wantErr})

	got, err := read(reader, options{})
	if !errors.Is(err, wantErr) {
		t.Fatalf("read() = %q, %v, want error %v", got, err, wantErr)
	}
}

func TestReadStopsAtEndOfInput(t *testing.T) {
	got, err := read(strings.NewReader("  first\nsecond  \n"), options{})
	if err != nil || got != "first\nsecond" {
		t.Fatalf("read() = %q, %v, want the trimmed input", got, err)
	}
}
