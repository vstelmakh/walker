package dirs

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vstelmakh/walker/internal/nav"
)

func TestGlobListerList(t *testing.T) {
	home := t.TempDir()
	for _, path := range []string{"project/b", "project/A", "project/.hidden", "project/app/src", ".config/walker", "other/c"} {
		mustMkdirAll(t, filepath.Join(home, path))
	}
	mustWriteFile(t, filepath.Join(home, "project", "file.txt"))
	mustSymlink(t, filepath.Join(home, "other", "c"), filepath.Join(home, "project", "link"))
	mustSymlink(t, filepath.Join(home, "project", "file.txt"), filepath.Join(home, "project", "file-link"))

	tests := []struct {
		name       string
		patterns   []string
		showHidden bool
		want       []string
	}{
		{name: "hidden excluded", patterns: []string{"~/project/*"}, want: []string{"~/project/A", "~/project/app", "~/project/b", "~/project/link"}},
		{
			name:       "hidden included",
			patterns:   []string{"~/project/*"},
			showHidden: true,
			want:       []string{"~/project/.hidden", "~/project/A", "~/project/app", "~/project/b", "~/project/link"},
		},
		{name: "hidden in a middle part", patterns: []string{"~/*/*"}, want: []string{"~/other/c", "~/project/A", "~/project/app", "~/project/b", "~/project/link"}},
		{name: "hidden named by pattern", patterns: []string{"~/.config/*"}, want: []string{"~/.config/walker"}},
		{name: "hidden wildcard in pattern", patterns: []string{"~/.*"}, want: []string{"~/.config"}},
		{name: "hidden named by escape", patterns: []string{`~/\.config/*`}, want: []string{"~/.config/walker"}},
		{name: "hidden named by class", patterns: []string{"~/[.]config/*"}, want: []string{"~/.config/walker"}},
		{name: "hidden matched by question mark", patterns: []string{"~/?config/*"}, want: nil},
		{name: "hidden matched by negated class", patterns: []string{"~/[^x]config/*"}, want: nil},
		{name: "several patterns sorted together", patterns: []string{"~/project/a*", "~/other/*"}, want: []string{"~/other/c", "~/project/app"}},
		{name: "duplicates dropped", patterns: []string{"~/project/a*", "~/project/*p"}, want: []string{"~/project/app"}},
		{name: "path without wildcard", patterns: []string{"~/project/app/src"}, want: []string{"~/project/app/src"}},
		{name: "unclean pattern", patterns: []string{"~/project//app/../a*"}, want: []string{"~/project/app"}},
		{name: "question mark and class", patterns: []string{"~/project/[Ab]", "~/othe?/*"}, want: []string{"~/other/c", "~/project/A", "~/project/b"}},
		{name: "no matches", patterns: []string{"~/missing/*"}, want: nil},
		{name: "no patterns", patterns: nil, want: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := GlobLister{Patterns: test.patterns, Home: home}.List(test.showHidden)
			if err != nil {
				t.Fatalf("List() error: %v", err)
			}
			if names := jumpNames(got); !slices.Equal(names, test.want) {
				t.Errorf("List() names = %q, want %q", names, test.want)
			}
		})
	}
}

func TestGlobListerListPaths(t *testing.T) {
	home := t.TempDir()
	mustMkdirAll(t, filepath.Join(home, "project", "app"))

	got, err := GlobLister{Patterns: []string{"~/project/*"}, Home: home}.List(false)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}

	want := []nav.Jump{{Name: "~/project/app", Path: filepath.Join(home, "project", "app")}}
	if !slices.Equal(got, want) {
		t.Errorf("List() = %+v, want %+v", got, want)
	}
}

func TestGlobListerListWithoutHome(t *testing.T) {
	dir := t.TempDir()
	mustMkdirAll(t, filepath.Join(dir, "app"))

	got, err := GlobLister{Patterns: []string{filepath.Join(dir, "*")}}.List(false)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}

	want := []string{filepath.Join(dir, "app")}
	if names := jumpNames(got); !slices.Equal(names, want) {
		t.Errorf("List() names = %q, want %q", names, want)
	}
}

func TestGlobListerListRelativePattern(t *testing.T) {
	t.Chdir(t.TempDir())
	mustMkdirAll(t, "app")
	wd, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}

	got, err := GlobLister{Patterns: []string{"*"}}.List(false)
	if err != nil {
		t.Fatalf("List() error: %v", err)
	}

	want := []nav.Jump{{Name: filepath.Join(wd, "app"), Path: filepath.Join(wd, "app")}}
	if !slices.Equal(got, want) {
		t.Errorf("List() = %+v, want %+v", got, want)
	}
}

func TestGlobListerListEscapesHome(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"home [1]", "h*me", "hxme", `h\me`} {
		mustMkdirAll(t, filepath.Join(root, name, "projects", "app"))
	}

	for _, home := range []string{filepath.Join(root, "home [1]"), filepath.Join(root, "h*me"), filepath.Join(root, `h\me`)} {
		t.Run(filepath.Base(home), func(t *testing.T) {
			got, err := GlobLister{Patterns: []string{"~/projects/*"}, Home: home}.List(false)
			if err != nil {
				t.Fatalf("List() error: %v", err)
			}
			want := []nav.Jump{{Name: "~/projects/app", Path: filepath.Join(home, "projects", "app")}}
			if !slices.Equal(got, want) {
				t.Errorf("List() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestGlobListerListEscapesCurrentDirectory(t *testing.T) {
	for _, name := range []string{"projects [old]", "a[b"} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			mustMkdirAll(t, filepath.Join(name, "app"))
			t.Chdir(name)
			wd, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}

			got, err := GlobLister{Patterns: []string{"*"}}.List(false)
			if err != nil {
				t.Fatalf("List() error: %v", err)
			}
			want := []nav.Jump{{Name: filepath.Join(wd, "app"), Path: filepath.Join(wd, "app")}}
			if !slices.Equal(got, want) {
				t.Errorf("List() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestEscapeGlob(t *testing.T) {
	tests := []struct {
		path, want string
	}{
		{path: "/home/alice", want: "/home/alice"},
		{path: "/a*b?c[d]", want: "/a[*]b[?]c[[]d]"},
		{path: `/a\b`, want: `/a\\b`},
	}
	for _, test := range tests {
		if got := escapeGlob(test.path); got != test.want {
			t.Errorf("escapeGlob(%q) = %q, want %q", test.path, got, test.want)
		}
	}
}

func TestGlobListerListError(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		home    string
		wantErr string
	}{
		{name: "empty pattern", pattern: "", home: "/home/alice", wantErr: `glob "": empty pattern`},
		{name: "recursive wildcard", pattern: "~/project/**", home: "/home/alice", wantErr: `glob "~/project/**": ** is not supported`},
		{name: "bad pattern", pattern: "/project/[", home: "/home/alice", wantErr: `glob "/project/[": syntax error in pattern`},
		{name: "home without home directory", pattern: "~/project/*", home: "", wantErr: `glob "~/project/*": no home directory`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := GlobLister{Patterns: []string{test.pattern}, Home: test.home}.List(false)
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("List() error = %v, want it to contain %q", err, test.wantErr)
			}
		})
	}
}

func jumpNames(jumps []nav.Jump) []string {
	var names []string
	for _, jump := range jumps {
		names = append(names, jump.Name)
	}
	return names
}
