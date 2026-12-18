// Package tty provides tty-aware printing.
package tty

import (
	"fmt"
	"io"
	"os"
	"sync"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/term"
)

var stdout = sync.OnceValue(func() io.Writer {
	return colorprofile.NewWriter(os.Stdout, os.Environ())
})

// Writer returns a writer to stdout that downgrades or strips ansi
// sequences according to the environment (NO_COLOR, CLICOLOR, CLICOLOR_FORCE)
// and the capabilities of the terminal.
func Writer() io.Writer {
	return stdout()
}

// Println handles println, striping ansi sequences if stdout is not a tty.
func Println(s string) {
	_, _ = fmt.Fprintln(stdout(), s)
}

// WindowSize gives a program that draws to stderr the size of the user's
// terminal when stderr isn't one. Script runners such as zx pipe stderr and
// forward it to the terminal, and Bubble Tea can't get a size from a pipe, so
// without this nothing is drawn.
func WindowSize() tea.ProgramOption {
	if term.IsTerminal(os.Stderr.Fd()) {
		return func(*tea.Program) {}
	}
	if w, h, err := term.GetSize(os.Stdin.Fd()); err == nil && w > 0 && h > 0 {
		return tea.WithWindowSize(w, h)
	}
	in, out, err := tea.OpenTTY()
	if err != nil {
		return func(*tea.Program) {}
	}
	defer in.Close()  //nolint:errcheck
	defer out.Close() //nolint:errcheck
	if w, h, err := term.GetSize(out.Fd()); err == nil && w > 0 && h > 0 {
		return tea.WithWindowSize(w, h)
	}
	return func(*tea.Program) {}
}
