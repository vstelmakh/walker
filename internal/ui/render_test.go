package ui

import (
	"slices"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestTruncateLeft(t *testing.T) {
	tests := []struct {
		s     string
		width int
		want  string
	}{
		{s: "/home/alice", width: 20, want: "/home/alice"},
		{s: "/home/alice", width: 11, want: "/home/alice"},
		{s: "/home/alice", width: 8, want: "…e/alice"},
		{s: "~/проекты", width: 5, want: "…екты"},
	}
	for _, test := range tests {
		if got := truncateLeft(test.s, test.width, "…"); got != test.want {
			t.Errorf("truncateLeft(%q, %d) = %q, want %q", test.s, test.width, got, test.want)
		}
	}
}

func TestHighlight(t *testing.T) {
	base := lipgloss.NewStyle().Italic(true)
	match := lipgloss.NewStyle().Bold(true)

	tests := []struct {
		name      string
		s         string
		positions []int
		want      string
	}{
		{name: "no positions", s: "abc", positions: nil, want: base.Render("abc")},
		{name: "runs", s: "abcd", positions: []int{0, 1, 3}, want: match.Render("ab") + base.Render("c") + match.Render("d")},
		{name: "byte offsets", s: "ébc", positions: []int{0, 3}, want: match.Render("é") + base.Render("b") + match.Render("c")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := highlight(test.s, test.positions, base, match); got != test.want {
				t.Errorf("highlight(%q, %v) = %q, want %q", test.s, test.positions, got, test.want)
			}
		})
	}
}

func TestPositionsFrom(t *testing.T) {
	tests := []struct {
		name      string
		positions []int
		offset    int
		want      []int
	}{
		{name: "no positions", positions: nil, offset: 2, want: []int{}},
		{name: "zero offset", positions: []int{0, 3}, offset: 0, want: []int{0, 3}},
		{name: "drops before offset", positions: []int{0, 2, 5}, offset: 2, want: []int{0, 3}},
		{name: "all before offset", positions: []int{0, 1}, offset: 4, want: []int{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := positionsFrom(test.positions, test.offset); !slices.Equal(got, test.want) {
				t.Errorf("positionsFrom(%v, %d) = %v, want %v", test.positions, test.offset, got, test.want)
			}
		})
	}
}

func TestFirstKeyLabel(t *testing.T) {
	tests := []struct {
		keys []string
		want string
	}{
		{keys: []string{"enter", "l"}, want: "↵"},
		{keys: []string{"ctrl+o"}, want: "ctrl+o"},
		{keys: nil, want: ""},
	}
	for _, test := range tests {
		if got := firstKeyLabel(test.keys, DefaultTheme().KeyLabels); got != test.want {
			t.Errorf("firstKeyLabel(%q) = %q, want %q", test.keys, got, test.want)
		}
	}
}

func TestSanitizePaste(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{name: "plain", in: "car", want: "car"},
		{name: "spaces stay", in: "my dir", want: "my dir"},
		{name: "first line", in: "car\nbob", want: "car"},
		{name: "windows newline", in: "car\r\nbob", want: "car"},
		{name: "carriage return", in: "car\rbob", want: "car"},
		{name: "leading newline", in: "\ncar", want: ""},
		{name: "control characters", in: "c\ta\x1br\x00", want: "car"},
		{name: "unicode", in: "тека", want: "тека"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := sanitizePaste(test.in); got != test.want {
				t.Errorf("sanitizePaste(%q) = %q, want %q", test.in, got, test.want)
			}
		})
	}
}
