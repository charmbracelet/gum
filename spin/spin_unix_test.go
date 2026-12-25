//go:build !windows

package spin

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"charm.land/gum/v2/internal/exit"
	"github.com/charmbracelet/x/xpty"
)

// runInTerminal runs the command with stdout and stderr attached to terminals
// and returns what gum itself printed to stdout.
func runInTerminal(t *testing.T, o Options) (string, error) {
	t.Helper()
	for _, b := range []*syncBuffer{&bothbuf, &outbuf, &errbuf} {
		b.mu.Lock()
		b.buf.Reset()
		b.mu.Unlock()
	}

	stdout, stderr := newTerminal(t), newTerminal(t)
	origStdout, origStderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdout.Slave(), stderr.Slave()
	defer func() { os.Stdout, os.Stderr = origStdout, origStderr }()

	go io.Copy(io.Discard, stderr) //nolint:errcheck
	printed := make(chan string)
	go func() {
		b, _ := io.ReadAll(stdout)
		printed <- string(b)
	}()

	err := o.Run()
	_ = stdout.Slave().Close()
	return <-printed, err
}

func newTerminal(t *testing.T) *xpty.UnixPty {
	t.Helper()
	pty, err := xpty.NewUnixPty(80, 24)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pty.Close() })
	return pty
}

func TestOutputOfShortCommands(t *testing.T) {
	for name, tt := range map[string]struct {
		options Options
		script  string
		status  int
		want    []string
	}{
		"show error": {
			options: Options{ShowError: true},
			script:  "echo denied >&2; exit 3",
			status:  3,
			want:    []string{"denied"},
		},
		"show error with both streams": {
			options: Options{ShowError: true},
			script:  "echo copying; echo denied >&2; exit 3",
			status:  3,
			want:    []string{"copying", "denied"},
		},
		"show output": {
			options: Options{ShowOutput: true},
			script:  "echo copying; echo done >&2",
			want:    []string{"copying", "done"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			tt.options.Command = []string{"sh", "-c", tt.script}
			// The output used to go missing only on some of the runs.
			for i := range 20 {
				got, err := runInTerminal(t, tt.options)
				if want := exit.ErrExit(tt.status); !errors.Is(err, want) {
					t.Fatalf("run %d: got error %v, want %v", i, err, want)
				}
				for _, want := range tt.want {
					if !strings.Contains(got, want) {
						t.Fatalf("run %d: got output %q, want it to contain %q", i, got, want)
					}
				}
			}
		})
	}
}

func TestBackgroundProcessDoesNotBlock(t *testing.T) {
	start := time.Now()
	got, err := runInTerminal(t, Options{
		ShowOutput: true,
		Command:    []string{"sh", "-c", "sleep 10 & echo started"},
	})
	if want := exit.ErrExit(0); !errors.Is(err, want) {
		t.Fatalf("got error %v, want %v", err, want)
	}
	if !strings.Contains(got, "started") {
		t.Errorf("got output %q, want it to contain %q", got, "started")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("took %s, want it to return without waiting for the background process", elapsed)
	}
}
