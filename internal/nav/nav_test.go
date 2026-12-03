package nav

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

var errDenied = errors.New("permission denied")

// fakeLister returns errDenied for a dir that is not in the map.
type fakeLister map[string][]string

func (f fakeLister) List(dir string, showHidden bool) ([]string, error) {
	entries, ok := f[dir]
	if !ok {
		return nil, errDenied
	}
	if showHidden {
		return entries, nil
	}
	return slices.DeleteFunc(slices.Clone(entries), func(name string) bool { return strings.HasPrefix(name, ".") }), nil
}

type prefixMatcher struct{}

func (prefixMatcher) Match(query string, names []string) []Match {
	var matches []Match
	for i, name := range names {
		if strings.HasPrefix(name, query) {
			matches = append(matches, Match{Index: i, Positions: []int{0}})
		}
	}
	return matches
}

var tree = fakeLister{
	"/":         {"home", "tmp"},
	"/home":     {"alice", "bob", "carol"},
	"/home/bob": {},
	"/tmp":      {"locked"},
	"/work":     {".git", "app", "docs"},
	"/work/app": {},
}

func TestNew(t *testing.T) {
	navigator := mustNew(t, "/home")

	assertState(t, navigator, "/home", []string{"alice", "bob", "carol"}, -1)
}

func TestNewError(t *testing.T) {
	_, err := New(tree, prefixMatcher{}, "/missing", false)
	if !errors.Is(err, errDenied) {
		t.Fatalf("New() error = %v, want %v", err, errDenied)
	}
}

func TestUpDown(t *testing.T) {
	navigator := mustNew(t, "/home")

	navigator.MoveUp()
	assertCursor(t, navigator, -1)

	navigator.MoveDown()
	navigator.MoveDown()
	navigator.MoveDown()
	assertCursor(t, navigator, 2)

	navigator.MoveDown()
	assertCursor(t, navigator, 2)

	navigator.MoveUp()
	assertCursor(t, navigator, 1)
}

func TestUpDownEmpty(t *testing.T) {
	navigator := mustNew(t, "/home/bob")

	navigator.MoveDown()
	navigator.MoveUp()
	assertCursor(t, navigator, -1)
}

func TestMoveToCurrent(t *testing.T) {
	navigator := mustNew(t, "/home")
	navigator.MoveDown()
	navigator.MoveDown()

	navigator.MoveToCurrent()

	assertCursor(t, navigator, -1)
}

func TestOpen(t *testing.T) {
	navigator := mustNew(t, "/home")
	navigator.MoveDown()
	navigator.MoveDown()

	mustSucceed(t, navigator.Open())

	assertState(t, navigator, "/home/bob", []string{}, -1)
}

func TestOpenCurrent(t *testing.T) {
	navigator := mustNew(t, "/home")

	mustSucceed(t, navigator.Open())

	assertState(t, navigator, "/home", []string{"alice", "bob", "carol"}, -1)
}

func TestOpenError(t *testing.T) {
	navigator := mustNew(t, "/tmp")
	navigator.MoveDown()

	if err := navigator.Open(); !errors.Is(err, errDenied) {
		t.Fatalf("Open() error = %v, want %v", err, errDenied)
	}

	assertState(t, navigator, "/tmp", []string{"locked"}, 0)
}

func TestBack(t *testing.T) {
	navigator := mustNew(t, "/home/bob")

	mustSucceed(t, navigator.Back())
	assertState(t, navigator, "/home", []string{"alice", "bob", "carol"}, 1)

	mustSucceed(t, navigator.Back())
	assertState(t, navigator, "/", []string{"home", "tmp"}, 0)
}

func TestBackRoot(t *testing.T) {
	navigator := mustNew(t, "/")
	navigator.MoveDown()

	mustSucceed(t, navigator.Back())

	assertState(t, navigator, "/", []string{"home", "tmp"}, 0)
}

func TestBackError(t *testing.T) {
	navigator, err := New(fakeLister{"/home": {"alice", "bob", "carol"}}, prefixMatcher{}, "/home", false)
	mustSucceed(t, err)

	if err := navigator.Back(); !errors.Is(err, errDenied) {
		t.Fatalf("Back() error = %v, want %v", err, errDenied)
	}

	assertState(t, navigator, "/home", []string{"alice", "bob", "carol"}, -1)
}

func TestNewShowHidden(t *testing.T) {
	navigator, err := New(tree, prefixMatcher{}, "/work", true)
	mustSucceed(t, err)

	assertState(t, navigator, "/work", []string{".git", "app", "docs"}, -1)
	assertShowHidden(t, navigator, true)
}

func TestToggleHidden(t *testing.T) {
	navigator := mustNew(t, "/work")
	navigator.MoveDown()
	navigator.MoveDown()
	assertState(t, navigator, "/work", []string{"app", "docs"}, 1)

	mustSucceed(t, navigator.ToggleHidden())
	assertState(t, navigator, "/work", []string{".git", "app", "docs"}, 2)
	assertShowHidden(t, navigator, true)

	mustSucceed(t, navigator.ToggleHidden())
	assertState(t, navigator, "/work", []string{"app", "docs"}, 1)
	assertShowHidden(t, navigator, false)
}

func TestToggleHiddenStaysAfterBack(t *testing.T) {
	navigator := mustNew(t, "/work/app")
	mustSucceed(t, navigator.ToggleHidden())

	mustSucceed(t, navigator.Back())

	assertState(t, navigator, "/work", []string{".git", "app", "docs"}, 1)
}

func TestToggleHiddenMovesCursorFromHiddenEntry(t *testing.T) {
	navigator, err := New(tree, prefixMatcher{}, "/work", true)
	mustSucceed(t, err)
	navigator.MoveDown()

	mustSucceed(t, navigator.ToggleHidden())

	assertState(t, navigator, "/work", []string{"app", "docs"}, -1)
}

func TestToggleHiddenKeepsQuery(t *testing.T) {
	navigator := mustNew(t, "/work")
	navigator.SetQuery(".")
	assertState(t, navigator, "/work", nil, 0)

	mustSucceed(t, navigator.ToggleHidden())

	if got := navigator.Query(); got != "." {
		t.Errorf("Query() = %q, want %q", got, ".")
	}
	assertState(t, navigator, "/work", []string{".git"}, 0)
}

func TestToggleHiddenError(t *testing.T) {
	lister := fakeLister{"/work": {".git", "app", "docs"}}
	navigator, err := New(lister, prefixMatcher{}, "/work", false)
	mustSucceed(t, err)
	delete(lister, "/work")

	if err := navigator.ToggleHidden(); !errors.Is(err, errDenied) {
		t.Fatalf("ToggleHidden() error = %v, want %v", err, errDenied)
	}

	assertState(t, navigator, "/work", []string{"app", "docs"}, -1)
	assertShowHidden(t, navigator, false)
}

func TestAtCurrent(t *testing.T) {
	navigator := mustNew(t, "/home")
	if !navigator.AtCurrent() {
		t.Error("AtCurrent() = false, want true")
	}

	navigator.MoveDown()
	if navigator.AtCurrent() {
		t.Error("AtCurrent() = true, want false")
	}
}

func TestSelected(t *testing.T) {
	navigator := mustNew(t, "/home")
	navigator.MoveDown()
	navigator.MoveDown()

	if got := navigator.Selected(); got != "/home/bob" {
		t.Errorf("Selected() = %q, want %q", got, "/home/bob")
	}
}

func TestSelectedCurrent(t *testing.T) {
	navigator := mustNew(t, "/home")

	if got := navigator.Selected(); got != "/home" {
		t.Errorf("Selected() = %q, want %q", got, "/home")
	}
}

func TestSetQuery(t *testing.T) {
	navigator := mustNew(t, "/home")

	navigator.SetQuery("b")

	if got := navigator.Entries()[0].Matched; !slices.Equal(got, []int{0}) {
		t.Errorf("Entries()[0].Matched = %v, want [0]", got)
	}

	if got := navigator.Query(); got != "b" {
		t.Errorf("Query() = %q, want %q", got, "b")
	}
	assertState(t, navigator, "/home", []string{"bob"}, 0)
	if navigator.AtCurrent() {
		t.Error("AtCurrent() = true, want false")
	}
	if got := navigator.Selected(); got != "/home/bob" {
		t.Errorf("Selected() = %q, want %q", got, "/home/bob")
	}
}

func TestSetQueryMovesCursorToBestMatch(t *testing.T) {
	navigator := mustNew(t, "/home")
	navigator.MoveDown()
	navigator.MoveDown()
	navigator.MoveDown()

	navigator.SetQuery("c")

	assertState(t, navigator, "/home", []string{"carol"}, 0)
}

func TestSetQueryNoMatches(t *testing.T) {
	navigator := mustNew(t, "/home")
	navigator.SetQuery("z")

	navigator.MoveDown()
	navigator.MoveUp()
	mustSucceed(t, navigator.Open())

	assertState(t, navigator, "/home", []string{}, 0)
	if navigator.AtCurrent() {
		t.Error("AtCurrent() = true, want false")
	}
	if got := navigator.Selected(); got != "/home" {
		t.Errorf("Selected() = %q, want %q", got, "/home")
	}
}

func TestSetQueryEmptyKeepsCursorEntry(t *testing.T) {
	navigator := mustNew(t, "/home")
	navigator.SetQuery("b")

	navigator.SetQuery("")

	assertState(t, navigator, "/home", []string{"alice", "bob", "carol"}, 1)
}

func TestMoveToCurrentWithQuery(t *testing.T) {
	navigator := mustNew(t, "/")
	navigator.SetQuery("t")

	navigator.MoveToCurrent()

	assertState(t, navigator, "/", []string{"tmp"}, 0)
}

func TestOpenClearsQuery(t *testing.T) {
	navigator := mustNew(t, "/home")
	navigator.SetQuery("b")

	mustSucceed(t, navigator.Open())

	assertState(t, navigator, "/home/bob", []string{}, -1)
	if got := navigator.Query(); got != "" {
		t.Errorf("Query() = %q, want empty", got)
	}
}

func TestBackClearsQuery(t *testing.T) {
	navigator := mustNew(t, "/home")
	navigator.SetQuery("b")

	mustSucceed(t, navigator.Back())

	assertState(t, navigator, "/", []string{"home", "tmp"}, 0)
	if got := navigator.Query(); got != "" {
		t.Errorf("Query() = %q, want empty", got)
	}
}

func TestCount(t *testing.T) {
	navigator := mustNew(t, "/home")
	assertCount(t, navigator, 3, 3)

	navigator.SetQuery("b")
	assertCount(t, navigator, 1, 3)

	navigator.SetQuery("z")
	assertCount(t, navigator, 0, 3)
}

// fakeJumps returns errDenied when it is nil.
type fakeJumps []Jump

func (f fakeJumps) List(showHidden bool) ([]Jump, error) {
	if f == nil {
		return nil, errDenied
	}
	if showHidden {
		return f, nil
	}
	return slices.DeleteFunc(slices.Clone(f), func(jump Jump) bool { return strings.Contains(jump.Path, "/.") }), nil
}

var jumps = fakeJumps{
	{Name: "~/app", Path: "/work/app"},
	{Name: "~/bob", Path: "/home/bob"},
	{Name: "~/home", Path: "/home"},
	{Name: "~/work/.git", Path: "/work/.git"},
}

func TestNewJumpList(t *testing.T) {
	navigator := mustNewJumpList(t)

	assertState(t, navigator, "", []string{"~/app", "~/bob", "~/home"}, 0)
	assertCount(t, navigator, 3, 3)
	if !navigator.InJumpList() {
		t.Error("InJumpList() = false, want true")
	}
	if navigator.AtCurrent() {
		t.Error("AtCurrent() = true, want false")
	}
}

func TestNewJumpListError(t *testing.T) {
	_, err := NewJumpList(tree, fakeJumps(nil), prefixMatcher{}, false)
	if !errors.Is(err, errDenied) {
		t.Fatalf("NewJumpList() error = %v, want %v", err, errDenied)
	}
}

func TestNewJumpListEmpty(t *testing.T) {
	navigator, err := NewJumpList(tree, fakeJumps{}, prefixMatcher{}, false)
	mustSucceed(t, err)

	mustSucceed(t, navigator.Open())

	assertState(t, navigator, "", []string{}, 0)
	if got := navigator.Selected(); got != "" {
		t.Errorf("Selected() = %q, want empty", got)
	}
}

func TestJumpListSelected(t *testing.T) {
	navigator := mustNewJumpList(t)
	navigator.MoveDown()

	if got := navigator.Selected(); got != "/home/bob" {
		t.Errorf("Selected() = %q, want %q", got, "/home/bob")
	}
}

func TestJumpListMoveToCurrent(t *testing.T) {
	navigator := mustNewJumpList(t)
	navigator.MoveDown()

	navigator.MoveToCurrent()

	assertCursor(t, navigator, 1)
}

func TestJumpListUpDown(t *testing.T) {
	navigator := mustNewJumpList(t)

	navigator.MoveUp()
	assertCursor(t, navigator, 0)

	navigator.MoveDown()
	navigator.MoveDown()
	navigator.MoveDown()
	assertCursor(t, navigator, 2)
}

func TestJumpListOpen(t *testing.T) {
	navigator := mustNewJumpList(t)
	navigator.MoveDown()
	navigator.MoveDown()

	mustSucceed(t, navigator.Open())

	assertState(t, navigator, "/home", []string{"alice", "bob", "carol"}, -1)
	if navigator.InJumpList() {
		t.Error("InJumpList() = true, want false")
	}
}

func TestJumpListOpenError(t *testing.T) {
	navigator, err := NewJumpList(tree, fakeJumps{{Name: "~/missing", Path: "/missing"}}, prefixMatcher{}, false)
	mustSucceed(t, err)

	if err := navigator.Open(); !errors.Is(err, errDenied) {
		t.Fatalf("Open() error = %v, want %v", err, errDenied)
	}

	assertState(t, navigator, "", []string{"~/missing"}, 0)
}

func TestJumpListBackReturnsToJumpList(t *testing.T) {
	navigator := mustNewJumpList(t)
	navigator.MoveDown()
	navigator.MoveDown()
	mustSucceed(t, navigator.Open())
	navigator.MoveDown()
	navigator.MoveDown()
	mustSucceed(t, navigator.Open())

	mustSucceed(t, navigator.Back())
	assertState(t, navigator, "/home", []string{"alice", "bob", "carol"}, 1)

	mustSucceed(t, navigator.Back())
	assertState(t, navigator, "", []string{"~/app", "~/bob", "~/home"}, 2)
}

func TestJumpListBackFromNestedJump(t *testing.T) {
	navigator := mustNewJumpList(t)
	navigator.MoveDown()
	mustSucceed(t, navigator.Open())

	mustSucceed(t, navigator.Back())

	assertState(t, navigator, "", []string{"~/app", "~/bob", "~/home"}, 1)
}

func TestJumpListBack(t *testing.T) {
	navigator := mustNewJumpList(t)
	navigator.MoveDown()

	mustSucceed(t, navigator.Back())

	assertState(t, navigator, "", []string{"~/app", "~/bob", "~/home"}, 1)
}

func TestJumpListBackError(t *testing.T) {
	navigator := mustNewJumpList(t)
	mustSucceed(t, navigator.Open())
	navigator.jumps = fakeJumps(nil)

	if err := navigator.Back(); !errors.Is(err, errDenied) {
		t.Fatalf("Back() error = %v, want %v", err, errDenied)
	}

	assertState(t, navigator, "/work/app", []string{}, -1)
}

func TestJumpListSetQuery(t *testing.T) {
	navigator := mustNewJumpList(t)

	navigator.SetQuery("~/b")
	assertState(t, navigator, "", []string{"~/bob"}, 0)
	if got := navigator.Selected(); got != "/home/bob" {
		t.Errorf("Selected() = %q, want %q", got, "/home/bob")
	}

	navigator.SetQuery("")
	assertState(t, navigator, "", []string{"~/app", "~/bob", "~/home"}, 1)
}

func TestJumpListToggleHidden(t *testing.T) {
	navigator := mustNewJumpList(t)
	navigator.MoveDown()
	navigator.MoveDown()

	mustSucceed(t, navigator.ToggleHidden())
	assertState(t, navigator, "", []string{"~/app", "~/bob", "~/home", "~/work/.git"}, 2)

	mustSucceed(t, navigator.ToggleHidden())
	assertState(t, navigator, "", []string{"~/app", "~/bob", "~/home"}, 2)
}

func TestJumpListToggleHiddenStaysAfterBack(t *testing.T) {
	navigator := mustNewJumpList(t)
	mustSucceed(t, navigator.Open())
	mustSucceed(t, navigator.ToggleHidden())

	mustSucceed(t, navigator.Back())

	assertState(t, navigator, "", []string{"~/app", "~/bob", "~/home", "~/work/.git"}, 0)
}

func mustNewJumpList(t *testing.T) *Navigator {
	t.Helper()
	navigator, err := NewJumpList(tree, jumps, prefixMatcher{}, false)
	if err != nil {
		t.Fatalf("NewJumpList() error: %v", err)
	}
	return navigator
}

func mustNew(t *testing.T, dir string) *Navigator {
	t.Helper()
	navigator, err := New(tree, prefixMatcher{}, dir, false)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	return navigator
}

func mustSucceed(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func assertState(t *testing.T, navigator *Navigator, dir string, entries []string, cursor int) {
	t.Helper()
	if got := navigator.Dir(); got != dir {
		t.Errorf("Dir() = %q, want %q", got, dir)
	}
	var names []string
	for _, entry := range navigator.Entries() {
		names = append(names, entry.Name)
	}
	if !slices.Equal(names, entries) {
		t.Errorf("Entries() names = %q, want %q", names, entries)
	}
	assertCursor(t, navigator, cursor)
}

func assertCount(t *testing.T, navigator *Navigator, matched, total int) {
	t.Helper()
	if gotMatched, gotTotal := navigator.Count(); gotMatched != matched || gotTotal != total {
		t.Errorf("Count() = %d, %d, want %d, %d", gotMatched, gotTotal, matched, total)
	}
}

func assertShowHidden(t *testing.T, navigator *Navigator, want bool) {
	t.Helper()
	if got := navigator.ShowHidden(); got != want {
		t.Errorf("ShowHidden() = %t, want %t", got, want)
	}
}

func assertCursor(t *testing.T, navigator *Navigator, cursor int) {
	t.Helper()
	if got := navigator.Cursor(); got != cursor {
		t.Errorf("Cursor() = %d, want %d", got, cursor)
	}
}
