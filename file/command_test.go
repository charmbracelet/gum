package file

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartingDirectory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	const filename = "report.txt"
	file := filepath.Join(dir, filename)
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "missing")

	for _, tt := range []struct {
		name    string
		options Options
		want    string
	}{
		{"regular file", Options{Path: file, Directory: true, File: true}, dir},
		{"relative file", Options{Path: filename, Directory: true}, dir},
		{"empty path", Options{Directory: true}, dir},
		{"directory", Options{Path: dir, Directory: true}, dir},
		{"missing path", Options{Path: missing, Directory: true}, missing},
		{"file selection only", Options{Path: file, File: true}, file},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.options.startingDirectory()
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("startingDirectory() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStartingDirectorySymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(target, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "alias")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}
	got, err := (Options{Path: link, Directory: true}).startingDirectory()
	if err != nil {
		t.Fatal(err)
	}
	if got != dir {
		t.Errorf("startingDirectory() = %q, want %q", got, dir)
	}
}
