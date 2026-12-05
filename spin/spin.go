// Package spin provides a shell script interface for the spinner bubble.
// https://github.com/charmbracelet/bubbles/tree/master/spinner
//
// It is useful for displaying that some task is running in the background
// while consuming it's output so that it is not shown to the user.
//
// For example, let's do a long running task: $ sleep 5
//
// We can simply prepend a spinner to this task to show it to the user, while
// performing the task / command in the background.
//
// $ gum spin -t "Taking a nap..." -- sleep 5
//
// The spinner will automatically exit when the task is complete.
package spin

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"syscall"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/xpty"
)

type model struct {
	spinner       spinner.Model
	title         string
	padding       []int
	align         string
	command       []string
	quitting      bool
	isTTY         bool
	usePTY        bool
	buffers       *commandOutput
	status        int
	stdout        string
	stderr        string
	output        string
	showStdout    bool
	showStderr    bool
	showError     bool
	captureOutput bool
	err           error
}

var executing *exec.Cmd

type commandOutput struct {
	combined synchronizedBuffer
	stdout   synchronizedBuffer
	stderr   synchronizedBuffer
}

type synchronizedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *synchronizedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n, _ := b.buf.Write(p)
	return n, nil
}

func (b *synchronizedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type errorMsg error

type finishCommandMsg struct {
	stdout string
	stderr string
	output string
	status int
}

func commandStart(command []string, usePTY, captureOutput bool, output *commandOutput) tea.Cmd {
	return func() tea.Msg {
		var args []string
		if len(command) > 1 {
			args = command[1:]
		}

		executing = exec.CommandContext(context.Background(), command[0], args...) //nolint:gosec
		executing.Stdin = os.Stdin

		// NOTE(@andreynering): We had issues with Git Bash on Windows
		// when it comes to handling PTYs, so we're falling back to
		// to redirecting stdout/stderr as usual to avoid issues.
		//nolint:nestif
		if usePTY && runtime.GOOS == "windows" {
			executing.Stdout = io.MultiWriter(&output.combined, &output.stdout)
			executing.Stderr = io.MultiWriter(&output.combined, &output.stderr)
			_ = executing.Run()
		} else if usePTY {
			stdoutPty, err := openPty(os.Stdout)
			if err != nil {
				return errorMsg(err)
			}
			defer stdoutPty.Close() //nolint:errcheck

			stderrPty, err := openPty(os.Stderr)
			if err != nil {
				return errorMsg(err)
			}
			defer stderrPty.Close() //nolint:errcheck

			if outUnixPty, isOutUnixPty := stdoutPty.(*xpty.UnixPty); isOutUnixPty {
				executing.Stdout = outUnixPty.Slave()
			}
			if errUnixPty, isErrUnixPty := stderrPty.(*xpty.UnixPty); isErrUnixPty {
				executing.Stderr = errUnixPty.Slave()
			}

			go io.Copy(io.MultiWriter(&output.combined, &output.stdout), stdoutPty) //nolint:errcheck
			go io.Copy(io.MultiWriter(&output.combined, &output.stderr), stderrPty) //nolint:errcheck

			if err = stdoutPty.Start(executing); err != nil {
				return errorMsg(err)
			}
			_ = xpty.WaitProcess(context.Background(), executing)
		} else if captureOutput {
			executing.Stdout = io.MultiWriter(&output.combined, &output.stdout)
			executing.Stderr = io.MultiWriter(&output.combined, &output.stderr)
			_ = executing.Run()
		} else {
			_ = executing.Run()
		}

		status := executing.ProcessState.ExitCode()
		if status == -1 {
			status = 1
		}

		return finishCommandMsg{
			stdout: output.stdout.String(),
			stderr: output.stderr.String(),
			output: output.combined.String(),
			status: status,
		}
	}
}

func commandAbort() tea.Msg {
	if executing != nil && executing.Process != nil {
		_ = executing.Process.Signal(syscall.SIGINT)
	}
	return tea.InterruptMsg{}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		commandStart(m.command, m.usePTY, m.captureOutput, m.buffers),
	)
}

func (m model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}

	var out string
	if m.showStderr {
		out += m.buffers.stderr.String()
	}
	if m.showStdout {
		out += m.buffers.stdout.String()
	}

	if !m.isTTY {
		return tea.NewView(m.title)
	}

	var header string
	if m.align == "left" {
		header = m.spinner.View() + " " + m.title
	} else {
		header = m.title + " " + m.spinner.View()
	}
	return tea.NewView(lipgloss.NewStyle().
		Padding(m.padding...).
		Render(header, "", out))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case finishCommandMsg:
		m.stdout = msg.stdout
		m.stderr = msg.stderr
		m.output = msg.output
		m.status = msg.status
		m.quitting = true
		return m, tea.Quit
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, commandAbort
		}
	case errorMsg:
		m.err = msg
		m.quitting = true
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.spinner, cmd = m.spinner.Update(msg)
	return m, cmd
}
