// Package config holds the user settings.
package config

type Config struct {
	// ShowHidden lists the directories whose names start with a dot.
	ShowHidden bool
	// Globs are the patterns of the jump list. When there are any, walker starts in the jump list.
	Globs []string
}

// Default returns the built-in settings.
func Default() Config {
	return Config{
		ShowHidden: false,
		Globs:      nil,
	}
}
