package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/vstelmakh/walker/internal/config"
)

func TestStartDir(t *testing.T) {
	t.Chdir(t.TempDir())
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error: %v", err)
	}

	tests := []struct {
		name string
		dir  string
		want string
	}{
		{name: "empty is the current directory", dir: "", want: wd},
		{name: "relative path", dir: "sub", want: filepath.Join(wd, "sub")},
		{name: "path with a dash", dir: "./-name", want: filepath.Join(wd, "-name")},
		{name: "absolute path", dir: "/tmp", want: "/tmp"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := startDir(test.dir)
			if err != nil {
				t.Fatalf("startDir() error: %v", err)
			}
			if got != test.want {
				t.Errorf("startDir() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestNewNavigator(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "projects", "app"), 0o755); err != nil {
		t.Fatal(err)
	}

	navigator, err := newNavigator("", config.Config{Globs: []string{"~/projects/*"}}, home)
	if err != nil {
		t.Fatalf("newNavigator() error: %v", err)
	}
	if !navigator.InJumpList() {
		t.Error("InJumpList() = false, want true")
	}
	if got := navigator.Selected(); got != filepath.Join(home, "projects", "app") {
		t.Errorf("Selected() = %q, want %q", got, filepath.Join(home, "projects", "app"))
	}
}

func TestNewNavigatorWithoutGlobs(t *testing.T) {
	dir := t.TempDir()

	navigator, err := newNavigator(dir, config.Config{}, "")
	if err != nil {
		t.Fatalf("newNavigator() error: %v", err)
	}
	if navigator.InJumpList() {
		t.Error("InJumpList() = true, want false")
	}
	if got := navigator.Dir(); got != dir {
		t.Errorf("Dir() = %q, want %q", got, dir)
	}
}

func TestNewNavigatorGlobError(t *testing.T) {
	if _, err := newNavigator("", config.Config{Globs: []string{"~/**"}}, t.TempDir()); err == nil {
		t.Fatal("newNavigator() error = nil, want error")
	}
}
