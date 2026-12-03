// Package ui renders the navigator in the terminal and maps keys to navigation actions.
package ui

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/vstelmakh/walker/internal/nav"
)

type Config struct {
	Keys  KeyMap
	Theme Theme
	// Home is shown as "~" in the path row. An empty value disables it.
	Home string
}

type Model struct {
	navigator *nav.Navigator
	config    Config
	width     int
	height    int
	offset    int
	err       error
	result    string
	selected  bool
}

func New(navigator *nav.Navigator, config Config) *Model {
	return &Model{navigator: navigator, config: config}
}

// Result returns the selected path. Reports ok as false when the user cancelled.
func (m *Model) Result() (path string, ok bool) {
	return m.result, m.selected
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyPressMsg:
		cmd = m.handleKey(msg)
	case tea.PasteMsg:
		m.handlePaste(msg)
	}
	m.offset = adjustOffset(m.offset, max(0, m.navigator.Cursor()), m.listHeight(), len(m.navigator.Entries()))
	return m, cmd
}

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	keys := m.config.Keys
	m.err = nil
	key := msg.String()
	query := m.navigator.Query()
	switch {
	case query != "" && slices.Contains(keys.Erase, key):
		m.navigator.SetQuery(dropLastRune(query))
	case slices.Contains(keys.Up, key):
		m.navigator.MoveUp()
	case slices.Contains(keys.Down, key):
		m.navigator.MoveDown()
	case slices.Contains(keys.Open, key):
		m.err = m.navigator.Open()
	case slices.Contains(keys.Back, key):
		if slices.Contains(keys.Erase, key) && !m.navigator.AtCurrent() {
			m.navigator.MoveToCurrent()
		} else {
			m.err = m.navigator.Back()
		}
	case slices.Contains(keys.Confirm, key):
		switch m.confirmAction() {
		case confirmOpen:
			m.err = m.navigator.Open()
		case confirmSelect:
			m.result = m.navigator.Dir()
			m.selected = true
			return tea.Quit
		}
	case slices.Contains(keys.Cancel, key):
		switch m.cancelAction() {
		case cancelClear:
			m.navigator.SetQuery("")
		case cancelTop:
			m.navigator.MoveToCurrent()
		case cancelQuit:
			return tea.Quit
		}
	case slices.Contains(keys.ToggleHidden, key):
		m.err = m.navigator.ToggleHidden()
	case slices.Contains(keys.Quit, key):
		return tea.Quit
	case msg.Text != "":
		m.navigator.SetQuery(query + msg.Text)
	}
	return nil
}

type confirmAction int

const (
	confirmOpen confirmAction = iota
	confirmSelect
)

type cancelAction int

const (
	cancelClear cancelAction = iota
	cancelTop
	cancelQuit
)

// Opens the selected entry. It selects the current directory when the cursor is on it.
func (m *Model) confirmAction() confirmAction {
	if m.navigator.AtCurrent() {
		return confirmSelect
	}
	return confirmOpen
}

// Clears the query first, then moves the cursor to the current directory, then quits.
// The jump list has no current directory, so it quits right after the query is clear.
func (m *Model) cancelAction() cancelAction {
	switch {
	case m.navigator.Query() != "":
		return cancelClear
	case m.navigator.InJumpList():
		return cancelQuit
	case !m.navigator.AtCurrent():
		return cancelTop
	default:
		return cancelQuit
	}
}

// Adds the first line of the pasted text to the query, like typed text.
func (m *Model) handlePaste(msg tea.PasteMsg) {
	m.err = nil
	if text := sanitizePaste(msg.Content); text != "" {
		m.navigator.SetQuery(m.navigator.Query() + text)
	}
}

func dropLastRune(s string) string {
	_, size := utf8.DecodeLastRuneInString(s)
	return s[:len(s)-size]
}

// Keeps the first line of pasted text and drops the control characters.
func sanitizePaste(s string) string {
	s, _, _ = strings.Cut(strings.ReplaceAll(s, "\r", "\n"), "\n")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// Returns the first visible index that keeps the cursor inside the window. Returns zero for a height of zero.
func adjustOffset(offset, cursor, height, total int) int {
	if height <= 0 {
		return 0
	}
	offset = min(offset, max(0, total-height))
	if cursor < offset {
		return cursor
	}
	if cursor >= offset+height {
		return cursor - height + 1
	}
	return offset
}
