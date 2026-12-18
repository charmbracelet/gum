//go:build !windows

package choose

import (
	"bytes"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/x/xpty"
)

// Script runners such as zx run gum with the keyboard on a terminal but
// stderr, where gum draws its UI, on a pipe that they forward to the
// terminal. The options must still be drawn there.
func TestRunDrawsOptions(t *testing.T) {
	for name, stderrIsPipe := range map[string]bool{
		"stderr is the terminal": false,
		"stderr is a pipe":       true,
	} {
		t.Run(name, func(t *testing.T) {
			pty, err := xpty.NewUnixPty(80, 24)
			if err != nil {
				t.Skipf("no pty: %v", err)
			}
			defer pty.Close() //nolint:errcheck

			ui := io.Reader(pty.Master())
			stderr := pty.Slave()
			if stderrIsPipe {
				r, w, err := os.Pipe()
				if err != nil {
					t.Fatal(err)
				}
				defer r.Close() //nolint:errcheck
				ui, stderr = r, w
			}
			stdoutR, stdoutW, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer stdoutR.Close()           //nolint:errcheck
			go io.Copy(io.Discard, stdoutR) //nolint:errcheck

			oldStdin, oldStdout, oldStderr := os.Stdin, os.Stdout, os.Stderr
			os.Stdin, os.Stdout, os.Stderr = pty.Slave(), stdoutW, stderr
			defer func() { os.Stdin, os.Stdout, os.Stderr = oldStdin, oldStdout, oldStderr }()

			var mu sync.Mutex
			var drawn bytes.Buffer
			go func() {
				buf := make([]byte, 4096)
				for {
					n, err := ui.Read(buf)
					mu.Lock()
					drawn.Write(buf[:n])
					mu.Unlock()
					if err != nil {
						return
					}
				}
			}()

			done := make(chan error, 1)
			go func() {
				done <- Options{
					Options:        []string{"core", "client1", "client2"},
					Header:         "Choose deploy platform:",
					Limit:          1,
					Height:         10,
					Cursor:         "> ",
					InputDelimiter: "\n",
				}.Run()
			}()

			sawOptions := false
			for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
				mu.Lock()
				sawOptions = strings.Contains(drawn.String(), "client2")
				mu.Unlock()
				if sawOptions {
					break
				}
				time.Sleep(20 * time.Millisecond)
			}

			_, _ = pty.Master().Write([]byte("\r"))
			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("Run: %v", err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("Run did not return after Enter")
			}

			if !sawOptions {
				mu.Lock()
				defer mu.Unlock()
				t.Fatalf("options were never drawn, UI output: %q", drawn.String())
			}
		})
	}
}
