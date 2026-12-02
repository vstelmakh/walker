// Package tilde shows paths in the home directory with "~" and expands "~" back to the home directory.
package tilde

import (
	"errors"
	"path/filepath"
	"strings"
)

// Abbreviate shows the home directory and paths inside it with "~". An empty home disables it.
func Abbreviate(path, home string) string {
	if home == "" {
		return path
	}
	if path == home {
		return "~"
	}
	if rest, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
		return "~" + string(filepath.Separator) + rest
	}
	return path
}

// Expand replaces "~" at the start of the path with home. Only "~" and "~" followed by a separator are expanded,
// so "~user" stays as it is. It fails for a path with "~" when home is empty.
func Expand(path, home string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, "~"+string(filepath.Separator)) {
		return path, nil
	}
	if home == "" {
		return "", errors.New("no home directory to expand ~")
	}
	return home + path[1:], nil
}
