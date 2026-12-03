// Package nav holds the navigation state: the current directory or the jump list, its entries, the search query and
// the cursor.
package nav

import (
	"path/filepath"
	"slices"
)

// currentCursor is the cursor on the current directory, which comes before the entries. The cursor can be on it only
// when the query is empty. The jump list has no current directory.
const currentCursor = -1

// Lister lists the names of the subdirectories in a directory. Hidden ones are included only when showHidden is true.
type Lister interface {
	List(dir string, showHidden bool) ([]string, error)
}

// JumpLister lists the directories of the jump list. Hidden ones are included only when showHidden is true.
type JumpLister interface {
	List(showHidden bool) ([]Jump, error)
}

// Jump is a directory of the jump list.
type Jump struct {
	// Name is the text that is shown and searched. It must be unique in the jump list.
	Name string
	// Path must be an absolute and clean path.
	Path string
}

// Matcher filters names against a search query and ranks them, best match first.
type Matcher interface {
	Match(query string, names []string) []Match
}

type Match struct {
	// Index is the index of the name in the names passed to Matcher.Match.
	Index int
	// Positions are the byte offsets of the characters in the name that match the query, in ascending order.
	Positions []int
}

type Entry struct {
	Name string
	// Matched are the byte offsets of the characters in Name that match the query, in ascending order.
	Matched []int
	path    string
}

type Navigator struct {
	lister     Lister
	jumps      JumpLister
	matcher    Matcher
	showHidden bool
	// dir is empty in the jump list.
	dir string
	// origin is the jump list entry that was opened last. Back from it returns to the jump list.
	origin string
	// items are all entries of dir, or of the jump list, before the query filters them.
	items   []Entry
	query   string
	entries []Entry
	// cursor is the index of the entry under the cursor, or currentCursor.
	cursor int
}

// Creates a navigator that starts in dir, which must be an absolute and clean path.
// showHidden is the start value, ToggleHidden changes it.
func New(lister Lister, matcher Matcher, dir string, showHidden bool) (*Navigator, error) {
	navigator := &Navigator{lister: lister, matcher: matcher, showHidden: showHidden}
	if err := navigator.loadDir(dir, ""); err != nil {
		return nil, err
	}
	return navigator, nil
}

// Creates a navigator that starts in the jump list. Open moves into a jump list entry, and the lister lists the
// directories from there. Back from that entry returns to the jump list.
// showHidden is the start value, ToggleHidden changes it.
func NewJumpList(lister Lister, jumps JumpLister, matcher Matcher, showHidden bool) (*Navigator, error) {
	navigator := &Navigator{lister: lister, jumps: jumps, matcher: matcher, showHidden: showHidden}
	if err := navigator.loadJumpList(""); err != nil {
		return nil, err
	}
	return navigator, nil
}

// Dir is the current directory. It is empty in the jump list.
func (n *Navigator) Dir() string {
	return n.dir
}

func (n *Navigator) InJumpList() bool {
	return n.dir == ""
}

func (n *Navigator) Query() string {
	return n.query
}

func (n *Navigator) ShowHidden() bool {
	return n.showHidden
}

// Entries are the subdirectory names, or the jump list names.
// When the query is not empty, they are only the names that match it, best match first, and can be empty.
// The caller must not change the slice.
func (n *Navigator) Entries() []Entry {
	return n.entries
}

func (n *Navigator) Count() (matched, total int) {
	return len(n.entries), len(n.items)
}

// Cursor is the index of the entry under the cursor in Entries. It is -1 when the cursor is on the current directory.
func (n *Navigator) Cursor() int {
	return n.cursor
}

func (n *Navigator) AtCurrent() bool {
	return n.cursor == currentCursor
}

// Selected returns the full path of the entry under the cursor. When the cursor is on the current directory or there
// are no entries, it returns the current directory, which is empty in the jump list.
func (n *Navigator) Selected() string {
	if n.AtCurrent() || len(n.entries) == 0 {
		return n.dir
	}
	return n.entries[n.cursor].path
}

// SetQuery filters the entries by the query. A non-empty query moves the cursor to the best match, so the cursor
// leaves the current directory. An empty query shows all entries and keeps the cursor on the entry it was on.
func (n *Navigator) SetQuery(query string) {
	previous := n.Selected()
	n.query = query
	n.rebuildEntries()
	if query == "" {
		n.moveCursorTo(previous)
	} else {
		n.cursor = 0
	}
}

func (n *Navigator) MoveUp() {
	if n.cursor > n.firstCursor() {
		n.cursor--
	}
}

func (n *Navigator) MoveDown() {
	if n.cursor < len(n.entries)-1 {
		n.cursor++
	}
}

// MoveToCurrent moves the cursor to the current directory. It does nothing when the query is not empty, and in the
// jump list, which has no current directory.
func (n *Navigator) MoveToCurrent() {
	if n.hasCurrent() {
		n.cursor = currentCursor
	}
}

// Open moves into the entry under the cursor and clears the query.
// It does nothing when the cursor is on the current directory or there are no entries.
func (n *Navigator) Open() error {
	if len(n.entries) == 0 || n.AtCurrent() {
		return nil
	}
	fromJumpList := n.InJumpList()
	target := n.entries[n.cursor].path
	if err := n.loadDir(target, ""); err != nil {
		return err
	}
	if fromJumpList {
		n.origin = target
	}
	return nil
}

// Back moves to the parent directory, clears the query and puts the cursor on the directory it came from.
// From the opened jump list entry, it returns to the jump list instead.
// It does nothing in the root directory and in the jump list.
func (n *Navigator) Back() error {
	if n.InJumpList() {
		return nil
	}
	if n.origin != "" && n.dir == n.origin {
		return n.loadJumpList(n.origin)
	}
	parent := filepath.Dir(n.dir)
	if parent == n.dir {
		return nil
	}
	return n.loadDir(parent, n.dir)
}

// ToggleHidden shows or hides the hidden directories and keeps the query.
// The cursor stays on the entry it was on. When that entry is not in the list anymore, it moves to the first row.
func (n *Navigator) ToggleHidden() error {
	items, err := n.list(!n.showHidden)
	if err != nil {
		return err
	}
	previous := n.Selected()
	n.showHidden = !n.showHidden
	n.items = items
	n.rebuildEntries()
	n.moveCursorTo(previous)
	return nil
}

// loadDir moves to dir and puts the cursor on the entry with the cursorOn path.
func (n *Navigator) loadDir(dir, cursorOn string) error {
	items, err := n.listDir(dir, n.showHidden)
	if err != nil {
		return err
	}
	n.dir = dir
	n.show(items, cursorOn)
	return nil
}

// loadJumpList moves to the jump list and puts the cursor on the entry with the cursorOn path.
func (n *Navigator) loadJumpList(cursorOn string) error {
	items, err := n.listJumps(n.showHidden)
	if err != nil {
		return err
	}
	n.dir = ""
	n.show(items, cursorOn)
	return nil
}

// show replaces the items, clears the query and puts the cursor on the entry with the cursorOn path.
func (n *Navigator) show(items []Entry, cursorOn string) {
	n.items = items
	n.query = ""
	n.rebuildEntries()
	n.moveCursorTo(cursorOn)
}

// list returns the entries of dir, or of the jump list when dir is empty.
func (n *Navigator) list(showHidden bool) ([]Entry, error) {
	if n.InJumpList() {
		return n.listJumps(showHidden)
	}
	return n.listDir(n.dir, showHidden)
}

func (n *Navigator) listJumps(showHidden bool) ([]Entry, error) {
	jumps, err := n.jumps.List(showHidden)
	if err != nil {
		return nil, err
	}
	items := make([]Entry, len(jumps))
	for i, jump := range jumps {
		items[i] = Entry{Name: jump.Name, path: jump.Path}
	}
	return items, nil
}

func (n *Navigator) listDir(dir string, showHidden bool) ([]Entry, error) {
	names, err := n.lister.List(dir, showHidden)
	if err != nil {
		return nil, err
	}
	items := make([]Entry, len(names))
	for i, name := range names {
		items[i] = Entry{Name: name, path: filepath.Join(dir, name)}
	}
	return items, nil
}

func (n *Navigator) rebuildEntries() {
	if n.query == "" {
		n.entries = n.items
		return
	}
	names := make([]string, len(n.items))
	for i, item := range n.items {
		names[i] = item.Name
	}
	matches := n.matcher.Match(n.query, names)
	n.entries = make([]Entry, len(matches))
	for i, match := range matches {
		n.entries[i] = n.items[match.Index]
		n.entries[i].Matched = match.Positions
	}
}

// Reports whether the cursor can be on the current directory, which is only when the query is empty and not in the
// jump list.
func (n *Navigator) hasCurrent() bool {
	return n.query == "" && !n.InJumpList()
}

// firstCursor is the top cursor position: the current directory when the cursor can be on it, otherwise the first entry.
func (n *Navigator) firstCursor() int {
	if n.hasCurrent() {
		return currentCursor
	}
	return 0
}

// moveCursorTo puts the cursor on the entry with the path. Without one, it puts the cursor on the first position.
func (n *Navigator) moveCursorTo(path string) {
	n.cursor = slices.IndexFunc(n.entries, func(entry Entry) bool { return entry.path == path })
	if n.cursor < 0 {
		n.cursor = n.firstCursor()
	}
}
