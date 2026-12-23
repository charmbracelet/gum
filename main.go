// Package main is Gum: a tool for glamorous shell scripts.
package main

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/gum/v2/internal/exit"
	"charm.land/lipgloss/v2"
	"github.com/alecthomas/kong"
)

const shaLen = 7

const defaultBool = "false"

var (
	// Version contains the application version number. It's set via ldflags
	// when building.
	Version = ""

	// CommitSHA contains the SHA of the commit that this application was built
	// against. It's set via ldflags when building.
	CommitSHA = ""
)

var bubbleGumPink = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))

func main() {
	if Version == "" {
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Sum != "" {
			Version = info.Main.Version
		} else {
			Version = "unknown (built from source)"
		}
	}
	version := fmt.Sprintf("gum version %s", Version)
	if len(CommitSHA) >= shaLen {
		version += " (" + CommitSHA[:shaLen] + ")"
	}

	gum := &Gum{}
	ctx := kong.Parse(gum, gumOptions(version)...)
	if err := ctx.Run(); err != nil {
		var ex exit.ErrExit
		if errors.As(err, &ex) {
			os.Exit(int(ex))
		}
		if errors.Is(err, tea.ErrInterrupted) {
			os.Exit(exit.StatusAborted)
		}
		if errors.Is(err, tea.ErrProgramKilled) {
			fmt.Fprintln(os.Stderr, "timed out")
			os.Exit(exit.StatusTimeout)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func gumOptions(version string) []kong.Option {
	return []kong.Option{
		kong.PostBuild(addStyleDefaults),
		kong.Description(fmt.Sprintf("A tool for %s shell scripts.", bubbleGumPink.Render("glamorous"))),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact:             true,
			Summary:             false,
			NoExpandSubcommands: true,
		}),
		kong.Vars{
			"version":                 version,
			"versionNumber":           Version,
			"defaultHeight":           "0",
			"defaultWidth":            "0",
			"defaultAlign":            "left",
			"defaultBorder":           "none",
			"defaultBorderForeground": "",
			"defaultBorderBackground": "",
			"defaultBackground":       "",
			"defaultForeground":       "",
			"defaultMargin":           "0 0",
			"defaultPadding":          "0 0",
			"defaultUnderline":        defaultBool,
			"defaultBold":             defaultBool,
			"defaultFaint":            defaultBool,
			"defaultItalic":           defaultBool,
			"defaultStrikethrough":    defaultBool,
		},
	}
}

// Kong reads environment variables in order, so existing overrides win.
func addStyleDefaults(parser *kong.Kong) error {
	err := kong.Visit(parser.Model, func(node kong.Visitable, next kong.Next) error {
		flag, ok := node.(*kong.Flag)
		if ok && flag.Group != nil && flag.Group.Key == "Style Flags" {
			// Component flags such as cursor.foreground share the same default.
			name := flag.Name[strings.LastIndexByte(flag.Name, '.')+1:]
			key := "GUM_STYLE_" + strings.ToUpper(strings.ReplaceAll(name, "-", "_"))
			flag.Envs = append(flag.Envs, key)
		}
		return next(nil)
	})
	if err != nil {
		return fmt.Errorf("configure shared style defaults: %w", err)
	}
	return nil
}
