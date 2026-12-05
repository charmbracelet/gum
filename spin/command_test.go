package spin

import (
	"io"
	"os"
	"strconv"
	"testing"

	"charm.land/gum/v2/internal/exit"
)

func TestSpinOutputHelper(t *testing.T) {
	if os.Getenv("GUM_SPIN_TEST_HELPER") == "" {
		return
	}
	_, _ = os.Stdout.WriteString("child-out")
	_, _ = os.Stderr.WriteString("child-err")
	status, _ := strconv.Atoi(os.Getenv("GUM_SPIN_TEST_EXIT"))
	os.Exit(status)
}

func TestRedirectedCommandOutput(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		options   Options
		wantOut   string
		wantError error
	}{
		{name: "success is quiet by default", wantError: exit.ErrExit(0)},
		{name: "failure is quiet by default", status: 7, wantError: exit.ErrExit(7)},
		{name: "show error is quiet on success", options: Options{ShowError: true}, wantError: exit.ErrExit(0)},
		{name: "show error prints failure output", status: 7, options: Options{ShowError: true}, wantOut: "both", wantError: exit.ErrExit(7)},
		{name: "show stdout on success", options: Options{ShowStdout: true}, wantOut: "child-out", wantError: exit.ErrExit(0)},
		{name: "show stderr on success", options: Options{ShowStderr: true}, wantOut: "child-err", wantError: exit.ErrExit(0)},
		{name: "show both on success", options: Options{ShowOutput: true}, wantOut: "both", wantError: exit.ErrExit(0)},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			stdout, stdoutReader, restoreStdout := redirectOutput(t, true)
			stderr, stderrReader, restoreStderr := redirectOutput(t, false)
			defer restoreStdout()
			defer restoreStderr()

			bothbuf.Reset()
			outbuf.Reset()
			errbuf.Reset()
			t.Setenv("GUM_SPIN_TEST_HELPER", "1")
			t.Setenv("GUM_SPIN_TEST_EXIT", strconv.Itoa(tt.status))
			testBinary, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			tt.options.Command = []string{testBinary, "-test.run=^TestSpinOutputHelper$"}
			gotErr := tt.options.Run()
			if gotErr != tt.wantError {
				t.Errorf("Run() error = %v, want %v", gotErr, tt.wantError)
			}
			gotOut := readOutput(t, stdout, stdoutReader)
			if tt.wantOut == "both" {
				if gotOut != "child-outchild-err" && gotOut != "child-errchild-out" {
					t.Errorf("stdout = %q, want both child streams", gotOut)
				}
			} else if gotOut != tt.wantOut {
				t.Errorf("stdout = %q, want %q", gotOut, tt.wantOut)
			}
			if got := readOutput(t, stderr, stderrReader); got != "" {
				t.Errorf("stderr = %q, want empty", got)
			}
		})
	}
}

func redirectOutput(t *testing.T, stdout bool) (*os.File, *os.File, func()) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	original := os.Stderr
	if stdout {
		original = os.Stdout
		os.Stdout = writer
	} else {
		os.Stderr = writer
	}
	return writer, reader, func() {
		if stdout {
			os.Stdout = original
		} else {
			os.Stderr = original
		}
		_ = writer.Close()
		_ = reader.Close()
	}
}

func readOutput(t *testing.T, writer, reader *os.File) string {
	t.Helper()
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	return string(out)
}
