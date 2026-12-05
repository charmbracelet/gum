package table

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestParseTableInputNoQuotesLeadingAndUnmatchedQuotes(t *testing.T) {
	t.Parallel()

	raw := "a\tb\n\"quoted\" start\ty\nsingle \" quote\tz\n"
	cols, rows, err := parseTableInput(strings.NewReader(raw), Options{NoQuotes: true}, '\t')
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	wantCols := []string{"a", "b"}
	if !reflect.DeepEqual(cols, wantCols) {
		t.Fatalf("columns = %#v, want %#v", cols, wantCols)
	}

	wantRows := [][]string{
		{`"quoted" start`, "y"},
		{`single " quote`, "z"},
	}
	if !reflect.DeepEqual(rows, wantRows) {
		t.Fatalf("rows = %#v, want %#v", rows, wantRows)
	}
}

func TestParseTableInputNoQuotesCRLFAndBOM(t *testing.T) {
	t.Parallel()

	raw := "\xef\xbb\xbfcol1\tcol2\r\n\"hi\"\tworld\r\n"
	cols, rows, err := parseTableInput(strings.NewReader(raw), Options{NoQuotes: true}, '\t')
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !reflect.DeepEqual(cols, []string{"col1", "col2"}) {
		t.Fatalf("unexpected cols: %#v", cols)
	}
	if !reflect.DeepEqual(rows, [][]string{{`"hi"`, "world"}}) {
		t.Fatalf("unexpected rows: %#v", rows)
	}
}

func TestParseTableInputNoQuotesFieldsPerRecordValidation(t *testing.T) {
	t.Parallel()

	mismatch := "a\tb\none\ttwo\tthree\n"
	if _, _, err := parseTableInput(strings.NewReader(mismatch), Options{NoQuotes: true}, '\t'); err == nil {
		t.Fatal("expected error for mismatched field count when FieldsPerRecord == 0")
	}

	cols, rows, err := parseTableInput(
		strings.NewReader("a\tb\tcee\none\n"),
		Options{NoQuotes: true, FieldsPerRecord: -1},
		'\t',
	)
	if err != nil {
		t.Fatalf("expected variable fields with FieldsPerRecord=-1 to succeed, got %v", err)
	}
	if len(cols) != 3 || len(rows) != 1 || len(rows[0]) != 1 {
		t.Fatalf("unexpected variable fields result: cols=%#v rows=%#v", cols, rows)
	}
}

func TestWriteSelectedRowNoQuotesDoesNotCSVQuote(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	err := writeSelectedRow(&buf, []string{`"quoted" start`, "y"}, 0, '\t', true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := buf.String(), "\"quoted\" start\ty\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	buf.Reset()
	err = writeSelectedRow(&buf, []string{`"quoted" start`, "y"}, 1, '\t', true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := buf.String(), "\"quoted\" start\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
