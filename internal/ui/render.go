package ui

import (
	"slices"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Keeps the end of a string and starts it with the ellipsis when it cuts.
func truncateLeft(s string, width int, ellipsis string) string {
	excess := ansi.StringWidth(s) - width
	if excess <= 0 {
		return s
	}
	return ellipsis + ansi.TruncateLeft(s, excess+ansi.StringWidth(ellipsis), "")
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

func highlight(s string, positions []int, base, match lipgloss.Style) string {
	var b strings.Builder
	runStart, runMatch, next := 0, false, 0
	flush := func(end int) {
		if end == runStart {
			return
		}
		style := base
		if runMatch {
			style = match
		}
		b.WriteString(style.Render(s[runStart:end]))
		runStart = end
	}

	for i := range s {
		isMatch := next < len(positions) && positions[next] == i
		if isMatch {
			next++
		}
		if isMatch != runMatch {
			flush(i)
			runMatch = isMatch
		}
	}
	flush(len(s))
	return b.String()
}

// positionsFrom returns the positions at or after offset, made relative to offset. The positions must be ascending.
func positionsFrom(positions []int, offset int) []int {
	start, _ := slices.BinarySearch(positions, offset)
	shifted := make([]int, len(positions)-start)
	for i, position := range positions[start:] {
		shifted[i] = position - offset
	}
	return shifted
}

func firstKeyLabel(keys []string, labels map[string]string) string {
	if len(keys) == 0 {
		return ""
	}
	if label, ok := labels[keys[0]]; ok {
		return label
	}
	return keys[0]
}
