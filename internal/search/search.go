// Package search ranks names against a fuzzy query.
package search

import (
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/sahilm/fuzzy"

	"github.com/vstelmakh/walker/internal/nav"
)

// separators are the characters that split a path into parts.
const separators = "/" + string(filepath.Separator)

// Matcher matches names with smart case: a lowercase query ignores case, a query with an uppercase letter does not.
// A name can be a path. A query without a separator matches only the last part of each name, so the start that the
// names have in common does not change the result. A query with a separator matches the full name.
type Matcher struct{}

// Match returns the names that match the query, best match first. The positions are byte offsets in the full name.
// Names with the same score keep their order. An empty query matches all names, with no positions.
func (Matcher) Match(query string, names []string) []nav.Match {
	if query == "" {
		matches := make([]nav.Match, len(names))
		for i := range matches {
			matches[i] = nav.Match{Index: i}
		}
		return matches
	}
	if strings.ContainsAny(query, separators) {
		return fuzzyMatch(query, names)
	}
	return matchLastParts(query, names)
}

// matchLastParts ignores the separators at the end of a name, so a root like "/" or `C:\` is its own last part.
func matchLastParts(query string, names []string) []nav.Match {
	starts := make([]int, len(names))
	lastParts := make([]string, len(names))
	for i, name := range names {
		starts[i] = strings.LastIndexAny(strings.TrimRight(name, separators), separators) + 1
		lastParts[i] = name[starts[i]:]
	}

	matches := fuzzyMatch(query, lastParts)
	for _, match := range matches {
		for i := range match.Positions {
			match.Positions[i] += starts[match.Index]
		}
	}
	return matches
}

func fuzzyMatch(query string, names []string) []nav.Match {
	caseSensitive := slices.ContainsFunc([]rune(query), unicode.IsUpper)
	found := fuzzy.Find(query, names)
	matches := make([]nav.Match, 0, len(found))
	for _, match := range found {
		positions := match.MatchedIndexes
		if caseSensitive {
			var ok bool
			if positions, ok = exactSubsequencePositions(query, match.Str); !ok {
				continue
			}
		}
		matches = append(matches, nav.Match{Index: match.Index, Positions: positions})
	}
	return matches
}

func exactSubsequencePositions(query, name string) ([]int, bool) {
	runes := []rune(query)
	positions := make([]int, 0, len(runes))
	for i, r := range name {
		if len(positions) == len(runes) {
			break
		}
		if r == runes[len(positions)] {
			positions = append(positions, i)
		}
	}
	return positions, len(positions) == len(runes)
}
