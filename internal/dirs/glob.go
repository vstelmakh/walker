package dirs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/vstelmakh/walker/internal/nav"
	"github.com/vstelmakh/walker/internal/tilde"
)

// Lists the directories that match glob patterns, for the jump list.
// A pattern uses the filepath.Match syntax and can start with "~" for the home directory. A relative pattern is
// relative to the current directory. "**" is not supported, because a recursive search can take very long.
type GlobLister struct {
	Patterns []string
	// Home replaces "~" in the patterns and is shown as "~" in the names. An empty value disables it.
	Home string
}

// List sorts the directories by name case-insensitively, drops duplicates and includes symbolic links to directories.
// A hidden directory, one whose name starts with a dot, is included when showHidden is true. It is also included when
// the pattern names it, for example ".config" in "~/.config/*" or ".*" in "~/.*".
// A pattern that matches nothing is not an error.
func (g GlobLister) List(showHidden bool) ([]nav.Jump, error) {
	var jumps []nav.Jump
	seen := make(map[string]bool)
	for _, pattern := range g.Patterns {
		paths, err := g.glob(pattern, showHidden)
		if err != nil {
			return nil, fmt.Errorf("glob %q: %w", pattern, err)
		}
		for _, path := range paths {
			if seen[path] {
				continue
			}
			seen[path] = true
			jumps = append(jumps, nav.Jump{Name: tilde.Abbreviate(path, g.Home), Path: path})
		}
	}

	slices.SortFunc(jumps, func(a, b nav.Jump) int { return compareNames(a.Name, b.Name) })
	return jumps, nil
}

func (g GlobLister) glob(pattern string, showHidden bool) ([]string, error) {
	if pattern == "" {
		return nil, errors.New("empty pattern")
	}
	if strings.Contains(pattern, "**") {
		return nil, errors.New("** is not supported")
	}
	absolute, err := g.absolute(pattern)
	if err != nil {
		return nil, err
	}
	matches, err := filepath.Glob(absolute)
	if err != nil {
		return nil, err
	}

	paths := make([]string, 0, len(matches))
	for _, match := range matches {
		if !showHidden && matchesHidden(absolute, match) {
			continue
		}
		if info, err := os.Stat(match); err != nil || !info.IsDir() {
			continue
		}
		paths = append(paths, match)
	}
	return paths, nil
}

// absolute returns the pattern as an absolute and clean pattern, so it has the same parts as the paths that match it.
// The home directory and the current directory that it adds are escaped, so the glob characters in their names match
// only themselves.
func (g GlobLister) absolute(pattern string) (string, error) {
	expanded, err := tilde.Expand(pattern, escapeGlob(g.Home))
	if err != nil {
		return "", err
	}
	// On Windows, a path like "C:dir" or "\dir" is not absolute either. Abs adds only the volume name to it.
	if !filepath.IsAbs(expanded) && filepath.VolumeName(expanded) == "" &&
		!strings.HasPrefix(expanded, string(filepath.Separator)) {
		wd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		expanded = escapeGlob(wd) + string(filepath.Separator) + expanded
	}
	return filepath.Abs(expanded)
}

// escapeGlob makes a path match only itself in a glob pattern. It puts "*", "?" and "[" in a character class, which
// works on every OS. A backslash is a separator on Windows, so it is escaped only on the other systems.
func escapeGlob(path string) string {
	var b strings.Builder
	for _, r := range path {
		switch {
		case r == '*' || r == '?' || r == '[':
			b.WriteString("[" + string(r) + "]")
		case r == '\\' && filepath.Separator != '\\':
			b.WriteString(`\\`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Reports whether a part of the path starts with a dot that a wildcard of the pattern matched. A dot that the pattern
// names, like ".config", `\.config` or "[.]config", does not count. The pattern must be clean, so it has the same
// number of parts as the paths that match it.
func matchesHidden(pattern, path string) bool {
	patternParts := strings.Split(pattern, string(filepath.Separator))
	for i, part := range strings.Split(path, string(filepath.Separator)) {
		if i < len(patternParts) && strings.HasPrefix(part, ".") && matchesWithoutDot(patternParts[i], part) {
			return true
		}
	}
	return false
}

// Reports whether the pattern part still matches when the dot at the start of the part is replaced with a NUL
// character. A wildcard matches the NUL too, but a dot that the pattern names does not. No path contains NUL, so the
// result depends only on the pattern.
func matchesWithoutDot(pattern, part string) bool {
	matched, _ := filepath.Match(pattern, "\x00"+part[1:])
	return matched
}
