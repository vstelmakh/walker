package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/vstelmakh/walker/internal/nav"
	"github.com/vstelmakh/walker/internal/tilde"
)

const (
	leftPadding = " "
	// nonListHeight is the number of rows around the list: the path row, the search line, two separators and the footer.
	nonListHeight    = 5
	minFooterGap     = 2
	minSelectHintGap = 2
)

// View is empty until the terminal size is known.
func (m *Model) View() tea.View {
	view := tea.NewView("")
	view.AltScreen = true
	if m.width == 0 || m.height == 0 {
		return view
	}

	lines := []string{m.pathRow(), m.searchLine(), m.separator()}
	lines = append(lines, m.list()...)
	lines = append(lines, m.separator(), m.footer())
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, m.width, "")
	}

	view.SetContent(strings.Join(lines, "\n"))
	view.Cursor = tea.NewCursor(m.cursorX(), 1)
	view.Cursor.Shape = tea.CursorBar
	return view
}

func (m *Model) separator() string {
	theme := m.config.Theme
	return leftPadding + theme.Separator.Render(strings.Repeat(theme.SeparatorSymbol, m.contentWidth()))
}

// pathRow shows the current directory. The row stands for the current directory, so it is selected when the cursor is on it.
// Otherwise, it ends with the name of the selected entry as a preview of the target path.
// In the jump list, it shows only the jump list symbol, because the entries are full paths and there is no current directory.
func (m *Model) pathRow() string {
	theme := m.config.Theme
	if m.navigator.InJumpList() {
		return m.listRow(theme.Path.Render(ansi.Truncate(theme.JumpListSymbol, m.rowWidth(), theme.EllipsisSymbol)), false)
	}
	selected := m.navigator.AtCurrent()
	path := tilde.Abbreviate(m.navigator.Dir(), m.config.Home)
	preview := ""
	if entries := m.navigator.Entries(); len(entries) > 0 && !selected {
		preview = entries[m.navigator.Cursor()].Name
		if !strings.HasSuffix(path, string(filepath.Separator)) {
			path += string(filepath.Separator)
		}
	}

	line := path + preview
	line = truncateLeft(line, m.rowWidth(), theme.EllipsisSymbol)
	// When the truncation cuts into the preview, all of the line is the preview.
	split := 0
	if strings.HasSuffix(line, preview) {
		split = len(line) - len(preview)
	}
	if !selected {
		return m.listRow(theme.Path.Render(line[:split])+theme.PathPreview.Render(line[split:]), false)
	}
	return m.listRow(theme.Selected.Render(line)+m.selectHint(ansi.StringWidth(line)), true)
}

// selectHint is right-aligned and includes the space before it. It is empty when it does not fit next to the path.
func (m *Model) selectHint(pathWidth int) string {
	theme := m.config.Theme
	hint := theme.SelectHintText
	space := m.rowWidth() - pathWidth - ansi.StringWidth(hint)
	if hint == "" || space < minSelectHintGap {
		return ""
	}
	return theme.Selected.Render(strings.Repeat(" ", space)) + theme.SelectHint.Render(hint)
}

func (m *Model) searchLine() string {
	theme := m.config.Theme
	query := m.navigator.Query()
	prompt := theme.Prompt
	if query != "" {
		prompt = theme.PromptWithQuery
	}
	line := leftPadding + prompt.Render(theme.PromptSymbol)
	width := m.contentWidth() - ansi.StringWidth(theme.PromptSymbol)
	if query == "" {
		return line + theme.Placeholder.Render(ansi.Truncate(theme.PlaceholderText, max(0, width), theme.EllipsisSymbol))
	}
	// One cell stays free for the terminal cursor after the query.
	return line + theme.Query.Render(truncateLeft(query, max(0, width-1), theme.EllipsisSymbol))
}

func (m *Model) cursorX() int {
	x := ansi.StringWidth(leftPadding + m.config.Theme.PromptSymbol + m.navigator.Query())
	return min(x, m.width-1)
}

func (m *Model) list() []string {
	theme := m.config.Theme
	entries, cursor := m.navigator.Entries(), m.navigator.Cursor()
	height := m.listHeight()

	var lines []string
	if len(entries) == 0 {
		text := theme.NoSubdirectoriesText
		switch {
		case m.navigator.Query() != "":
			text = theme.NoMatchesText
		case m.navigator.InJumpList():
			text = theme.NoJumpsText
		}
		text = ansi.Truncate(text, m.rowWidth(), theme.EllipsisSymbol)
		lines = append(lines, m.listRow(theme.EmptyList.Render(text), false))
	}
	end := min(len(entries), m.offset+height)
	for i := m.offset; i < end; i++ {
		lines = append(lines, m.entry(entries[i], i == cursor))
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	return lines
}

// entry cuts a path that does not fit from the left, so its last part stays visible. When the last part alone does not
// fit, it shows only the last part and cuts it from the right, so its start stays visible. That is where a match
// usually is. A name without a separator is cut from the right.
func (m *Model) entry(entry nav.Entry, selected bool) string {
	theme := m.config.Theme
	base, match := theme.Entry, theme.EntryMatch
	if selected {
		base, match = theme.Selected, theme.SelectedMatch
	}

	name, width := entry.Name, m.rowWidth()
	excess := ansi.StringWidth(name) - width
	switch {
	case excess <= 0:
		return m.listRow(highlight(name, entry.Matched, base, match), selected)
	case !strings.ContainsRune(name, filepath.Separator):
		text := ansi.Truncate(highlight(name, entry.Matched, base, match), width, base.Render(theme.EllipsisSymbol))
		return m.listRow(text, selected)
	}

	ellipsis, ellipsisWidth := base.Render(theme.EllipsisSymbol), ansi.StringWidth(theme.EllipsisSymbol)
	start := strings.LastIndexByte(name, filepath.Separator) + 1
	if lastPart := name[start:]; ansi.StringWidth(lastPart)+ellipsisWidth > width {
		text := highlight(lastPart, positionsFrom(entry.Matched, start), base, match)
		return m.listRow(ellipsis+ansi.Truncate(text, max(0, width-ellipsisWidth), ellipsis), selected)
	}

	rest := ansi.TruncateLeft(name, excess+ellipsisWidth, "")
	positions := positionsFrom(entry.Matched, len(name)-len(rest))
	return m.listRow(ellipsis+highlight(rest, positions, base, match), selected)
}

// listRow starts a selected row with the marker and fills it to the full width.
// Other rows start with spaces of the marker width, so the text lines up.
func (m *Model) listRow(text string, selected bool) string {
	theme := m.config.Theme
	if !selected {
		return leftPadding + strings.Repeat(" ", ansi.StringWidth(theme.MarkerSymbol)) + text
	}
	line := leftPadding + theme.Marker.Render(theme.MarkerSymbol) + text
	if fill := m.width - ansi.StringWidth(line); fill > 0 {
		line += theme.Selected.Render(strings.Repeat(" ", fill))
	}
	return line
}

func (m *Model) footer() string {
	theme := m.config.Theme
	matched, total := m.navigator.Count()
	left := theme.Counter.Render(fmt.Sprintf("%d/%d  %s", matched, total, theme.hiddenState(m.navigator.ShowHidden())))

	right := theme.Hint.Render(m.hints())
	if m.err != nil {
		right = theme.Error.Render(theme.ErrorPrefix + m.err.Error())
	}

	width := m.contentWidth()
	space := width - ansi.StringWidth(left) - minFooterGap
	if ansi.StringWidth(right) > space {
		right = ansi.Truncate(right, max(0, space), theme.EllipsisSymbol)
	}
	gap := width - ansi.StringWidth(left) - ansi.StringWidth(right)
	return leftPadding + left + strings.Repeat(" ", max(0, gap)) + right
}

func (m *Model) hints() string {
	keys, theme := m.config.Keys, m.config.Theme
	var hints []string
	for _, hint := range []struct {
		keys   []string
		action string
		hidden bool
	}{
		{keys: keys.Confirm, action: theme.confirmHint(m.confirmAction())},
		{keys: keys.Back, action: theme.HintBackText, hidden: m.navigator.InJumpList()},
		{keys: keys.Cancel, action: theme.cancelHint(m.cancelAction())},
	} {
		if hint.hidden {
			continue
		}
		if label := firstKeyLabel(hint.keys, theme.KeyLabels); label != "" {
			hints = append(hints, label+" "+hint.action)
		}
	}
	return strings.Join(hints, "  ")
}

// Returns the width for the text of a list row.
func (m *Model) rowWidth() int {
	return max(0, m.contentWidth()-ansi.StringWidth(m.config.Theme.MarkerSymbol))
}

// Returns the width without the padding.
func (m *Model) contentWidth() int {
	return max(0, m.width-ansi.StringWidth(leftPadding))
}

// Returns the number of rows for the list. It is at least one.
func (m *Model) listHeight() int {
	return max(1, m.height-nonListHeight)
}
