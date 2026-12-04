package completion

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alecthomas/kong"
)

// Regression for charmbracelet/gum#553: sourcing the fish script must still
// complete directories after a subcommand, as in `gum choose my<TAB>` -> mydir.
func TestFishCompletion_completes_directories_after_choose(t *testing.T) {
	script := fishCompletionScript(t)

	if line := unconditionalNoFiles(script); line != "" {
		t.Fatalf("fish script disables file completion for every gum argument: %s", line)
	}

	fish, err := exec.LookPath("fish")
	if err != nil {
		t.Log("fish is not installed; checked the generated script only")
		return
	}

	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "mydir"), 0o755); err != nil {
		t.Fatal(err)
	}

	got := fishComplete(t, fish, dir, script, "gum choose my")
	if !hasCompletion(got, "mydir") {
		t.Fatalf("gum choose my<TAB> did not complete mydir, got %q", got)
	}

	subs := fishComplete(t, fish, dir, script, "gum ")
	if !hasCompletion(subs, "choose") {
		t.Fatalf("gum <TAB> did not complete the choose subcommand, got %q", subs)
	}
}

func fishCompletionScript(t *testing.T) string {
	t.Helper()

	var cli struct {
		Choose struct {
			Options []string `arg:"" optional:"" help:"Options to choose from."`
		} `cmd:"" help:"Choose an option from a list of choices"`
		Completion Completion `cmd:"" hidden:""`
	}
	var out strings.Builder
	parser := kong.Must(&cli, kong.Name("gum"), kong.Writers(&out, &out))
	ctx, err := parser.Parse([]string{"completion", "fish"})
	if err != nil {
		t.Fatal(err)
	}
	if err := ctx.Run(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func fishComplete(t *testing.T, fish, dir, script, cmdline string) string {
	t.Helper()

	path := filepath.Join(dir, "gum.fish")
	if err := os.WriteFile(path, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(fish, "-c", "source $argv[1]; complete -C $argv[2]", path, cmdline)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fish complete %q: %v\n%s", cmdline, err, out)
	}
	return string(out)
}

func hasCompletion(out, name string) bool {
	for _, line := range strings.Split(out, "\n") {
		token, _, _ := strings.Cut(line, "\t")
		if strings.TrimSuffix(token, "/") == name {
			return true
		}
	}
	return false
}

// unconditionalNoFiles reports a complete rule that turns off file completion
// for every argument. Option-scoped -f and rules gated by -n do not.
func unconditionalNoFiles(script string) string {
	for _, line := range strings.Split(script, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "complete" {
			continue
		}
		noFiles := false
		conditioned := false
		optionScoped := false
		for _, field := range fields[1:] {
			switch field {
			case "-f", "--no-files", "-x", "--exclusive":
				noFiles = true
			case "-n", "--condition":
				conditioned = true
			case "-s", "-l", "-o", "--short-option", "--long-option", "--old-option":
				optionScoped = true
			}
		}
		if noFiles && !conditioned && !optionScoped {
			return line
		}
	}
	return ""
}
