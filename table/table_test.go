package table

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestRunPrint(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	stdout, err := os.CreateTemp(t.TempDir(), "table-stdout-*")
	if err != nil {
		t.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = stdout
	defer func() {
		os.Stdout = oldStdout
	}()

	tests := []struct {
		name string
		data string
		opts Options
		want string
	}{
		{
			name: "columns from first row",
			data: "Name,Count\nAda,2\nGrace,3\n",
			opts: Options{Print: true, Separator: ",", Border: "none"},
			want: "              \n Name   Count \n              \n Ada    2     \n Grace  3     \n",
		},
		{
			name: "custom separator and columns",
			data: "Ada|9\nLin|10\n",
			opts: Options{
				Print:     true,
				Separator: "|",
				Columns:   []string{"Person", "Score"},
				Border:    "none",
			},
			want: "               \n Person  Score \n               \n Ada     9     \n Lin     10    \n",
		},
	}

	var want []string
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTableInput(t, tt.data)
			tt.opts.File = path
			if err := tt.opts.Run(); err != nil {
				t.Fatal(err)
			}
			want = append(want, tt.want)
		})
	}

	os.Stdout = oldStdout
	if err := stdout.Sync(); err != nil {
		t.Fatal(err)
	}
	if _, err := stdout.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(stdout)
	if err != nil {
		t.Fatal(err)
	}
	if expected := strings.Join(want, ""); string(got) != expected {
		t.Errorf("expected %q, got %q", expected, string(got))
	}
	if err := stdout.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRunInputValidation(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		opts    Options
		wantErr string
	}{
		{
			name:    "separator must be one character",
			data:    "a,b\n",
			opts:    Options{Print: true, Separator: "||"},
			wantErr: "separator must be single character",
		},
		{
			name:    "record has wrong number of fields",
			data:    "a,b\nvalue\n",
			opts:    Options{Print: true, Separator: ",", FieldsPerRecord: 2},
			wantErr: "invalid data provided",
		},
		{
			name:    "record has more fields than columns",
			data:    "one,two\n",
			opts:    Options{Print: true, Separator: ",", Columns: []string{"only"}},
			wantErr: "invalid number of columns",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.opts.File = writeTableInput(t, tt.data)
			err := tt.opts.Run()
			if err == nil || err.Error() != tt.wantErr {
				t.Errorf("expected error %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestRunWithoutInput(t *testing.T) {
	input, err := os.CreateTemp(t.TempDir(), "table-stdin-*")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()

	oldStdin := os.Stdin
	os.Stdin = input
	defer func() {
		os.Stdin = oldStdin
	}()

	err = (Options{Print: true}).Run()
	if err == nil || err.Error() != "no data provided" {
		t.Errorf("expected no-data error, got %v", err)
	}
}

func writeTableInput(t *testing.T, data string) string {
	t.Helper()

	input, err := os.CreateTemp(t.TempDir(), "table-input-*")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(input, strings.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	if err := input.Close(); err != nil {
		t.Fatal(err)
	}
	return input.Name()
}
