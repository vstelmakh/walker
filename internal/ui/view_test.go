package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/vstelmakh/walker/internal/nav"
	"github.com/vstelmakh/walker/internal/search"
)

func TestViewEmpty(t *testing.T) {
	model := newModel(t, "/home/bob")

	assertView(t, model, " ▌/home/bob")
	assertView(t, model, " : type to search\n"+testSeparator+"\n  no subdirectories")
	assertView(t, model, testSeparator+"\n 0/0")
}

func TestViewScrolls(t *testing.T) {
	model := newModel(t, "/home")
	model.Update(tea.WindowSizeMsg{Width: 80, Height: 7})
	separator := " " + strings.Repeat("─", 79)
	pathRow := " ▌/home" + strings.Repeat(" ", 57) + "select directory"

	assertView(t, model, pathRow+"\n : type to search\n"+separator+"\n  alice\n  bob\n"+separator+"\n 5/5")

	send(model, keyDown, keyDown, keyDown)
	assertView(t, model, "  /home/carol\n : type to search\n"+separator+"\n  bob\n ▌carol\n"+separator)
}

func TestViewFitsWidth(t *testing.T) {
	model := newModel(t, "/home")
	model.config.Home = ""
	model.Update(tea.WindowSizeMsg{Width: 5, Height: 10})

	lines := strings.Split(model.View().Content, "\n")
	for i, line := range lines {
		if width := ansi.StringWidth(line); width > 5 {
			t.Errorf("line %d width = %d, want at most 5: %q", i, width, ansi.Strip(line))
		}
	}
	if got := ansi.Strip(lines[2]); got != " ────" {
		t.Errorf("separator = %q, want %q", got, " ────")
	}
	if got := ansi.Strip(lines[0]); got != " ▌…me" {
		t.Errorf("path row = %q, want %q", got, " ▌…me")
	}
	if got := ansi.StringWidth(lines[0]); got != 5 {
		t.Errorf("path row width = %d, want 5", got)
	}
}

func TestViewEmptyUntilSizeKnown(t *testing.T) {
	navigator, err := nav.New(tree, search.Matcher{}, "/home", false)
	if err != nil {
		t.Fatal(err)
	}
	model := New(navigator, Config{Keys: DefaultKeyMap(), Theme: DefaultTheme()})

	if view := model.View(); view.Content != "" || view.Cursor != nil {
		t.Errorf("View() = %q, cursor %+v, want empty", view.Content, view.Cursor)
	}
}

func TestViewFitsNarrowWidth(t *testing.T) {
	states := map[string][]tea.Msg{
		"current selected": nil,
		"entry selected":   {keyDown},
		"query":            typed("a"),
		"no matches":       typed("zz"),
		"error":            {keyDown, keyDown, keyRight},
	}
	for name, msgs := range states {
		for width := 1; width <= 10; width++ {
			model := newModel(t, "/home")
			model.Update(tea.WindowSizeMsg{Width: width, Height: testHeight})
			send(model, msgs...)

			for i, line := range strings.Split(model.View().Content, "\n") {
				if got := ansi.StringWidth(line); got > width {
					t.Errorf("%s, width %d, line %d width = %d: %q", name, width, i, got, ansi.Strip(line))
				}
			}
		}
	}
}

func TestViewPathRow(t *testing.T) {
	theme := DefaultTheme()
	marker := leftPadding + theme.Marker.Render(theme.MarkerSymbol)
	tests := []struct {
		name  string
		dir   string
		width int
		down  int
		want  string
	}{
		{name: "selected", dir: "/home", width: 60, down: 0, want: marker + theme.Selected.Render("/home")},
		{name: "entry", dir: "/home", width: 60, down: 1, want: "  " + theme.Path.Render("/home/") + theme.PathPreview.Render("alice")},
		{name: "root", dir: "/", width: 60, down: 1, want: "  " + theme.Path.Render("/") + theme.PathPreview.Render("home")},
		{name: "cut path", dir: "/home", width: 9, down: 1, want: "  " + theme.Path.Render("…/") + theme.PathPreview.Render("alice")},
		{name: "cut preview", dir: "/home", width: 5, down: 1, want: "  " + theme.Path.Render("") + theme.PathPreview.Render("…ce")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := newModel(t, test.dir)
			model.Update(tea.WindowSizeMsg{Width: test.width, Height: 10})
			for range test.down {
				send(model, keyDown)
			}

			row := strings.Split(model.View().Content, "\n")[0]
			if !strings.HasPrefix(row, test.want) {
				t.Errorf("path row = %q, want prefix %q", row, test.want)
			}
		})
	}
}

func TestViewSelectHint(t *testing.T) {
	tests := []struct {
		name  string
		width int
		down  int
		want  string
	}{
		{name: "fits", width: 25, want: " ▌/home  select directory"},
		{name: "too narrow", width: 24, want: " ▌/home"},
		{name: "entry selected", width: 25, down: 1, want: "  /home/alice"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := newModel(t, "/home")
			model.Update(tea.WindowSizeMsg{Width: test.width, Height: 10})
			for range test.down {
				send(model, keyDown)
			}

			row := strings.Split(model.View().Content, "\n")[0]
			if got := strings.TrimRight(ansi.Strip(row), " "); got != test.want {
				t.Errorf("path row = %q, want %q", got, test.want)
			}
			if got := ansi.StringWidth(row); test.down == 0 && got != test.width {
				t.Errorf("path row width = %d, want %d", got, test.width)
			}
		})
	}
}

func TestViewPromptStyle(t *testing.T) {
	model := newModel(t, "/home")
	theme := model.config.Theme
	idle := leftPadding + theme.Prompt.Render(theme.PromptSymbol)
	active := leftPadding + theme.PromptWithQuery.Render(theme.PromptSymbol)
	searchLine := func() string { return strings.Split(model.View().Content, "\n")[1] }

	if line := searchLine(); !strings.HasPrefix(line, idle) {
		t.Errorf("search line = %q, want prefix %q", line, idle)
	}

	send(model, typed("a")...)
	if line := searchLine(); !strings.HasPrefix(line, active) {
		t.Errorf("search line = %q, want prefix %q", line, active)
	}

	send(model, keyBack)
	if line := searchLine(); !strings.HasPrefix(line, idle) {
		t.Errorf("search line = %q, want prefix %q", line, idle)
	}
}

func TestViewHome(t *testing.T) {
	model := newModel(t, "/home")
	model.config.Home = "/home"

	assertView(t, model, " ▌~")
}

func TestViewHighlightsMatches(t *testing.T) {
	model := newModel(t, "/home")

	send(model, typed("bo")...)

	theme := model.config.Theme
	want := theme.SelectedMatch.Render("bo") + theme.Selected.Render("b")
	if content := model.View().Content; !strings.Contains(content, want) {
		t.Errorf("View() does not contain the highlighted match %q:\n%q", want, content)
	}
}

func TestViewHints(t *testing.T) {
	model := newModel(t, "/home")
	assertView(t, model, "↵ select  ← back  esc cancel")

	send(model, keyDown)
	assertView(t, model, "↵ open  ← back  esc top")

	send(model, typed("b")...)
	assertView(t, model, "↵ open  ← back  esc clear")
}

func TestViewCustomTexts(t *testing.T) {
	model := newModel(t, "/home")
	model.config.Theme.HintSelectText = "pick"
	model.config.Theme.HintBackText = "up"
	model.config.Theme.HintCancelText = "quit"
	model.config.Theme.ErrorPrefix = "oops: "
	model.config.Theme.KeyLabels = map[string]string{"enter": "RET"}

	assertView(t, model, "RET pick  left up  esc quit")

	send(model, keyDown, keyRight)
	assertView(t, model, "oops: permission denied")
}

func TestViewCounter(t *testing.T) {
	model := newModel(t, "/home")
	assertView(t, model, " 5/5")

	send(model, typed("ca")...)
	assertView(t, model, " 1/5")
}

func TestViewHiddenState(t *testing.T) {
	model := newModel(t, "/home")
	assertView(t, model, " 5/5  ○ hidden ")

	send(model, keyCtrlH)
	assertView(t, model, " 5/5  ● hidden ")
}

func TestViewCursor(t *testing.T) {
	model := newModel(t, "/home")

	send(model, typed("bo")...)

	cursor := model.View().Cursor
	if cursor == nil || cursor.X != 5 || cursor.Y != 1 {
		t.Errorf("Cursor = %+v, want X 5, Y 1", cursor)
	}
}

func TestViewJumpList(t *testing.T) {
	model := newJumpListModel(t, testJumps)

	assertView(t, model, "  *\n : type to search\n")
	assertView(t, model, "\n ▌~/home\n  ~/work\n")
	assertView(t, model, " 2/2  ○ hidden")
	assertView(t, model, "↵ open  esc cancel")

	send(model, typed("h")...)
	assertView(t, model, "↵ open  esc clear")
}

func TestViewJumpListEmpty(t *testing.T) {
	model := newJumpListModel(t, fakeJumps{})
	assertView(t, model, "no matching directories")

	send(model, typed("x")...)
	assertView(t, model, "no matches")
}

func TestViewJumpListCutsFromLeft(t *testing.T) {
	model := newJumpListModel(t, fakeJumps{{Name: "~/projects/walker", Path: "/projects/walker"}})
	theme := model.config.Theme
	model.Update(tea.WindowSizeMsg{Width: 10, Height: testHeight})

	assertView(t, model, "\n ▌…/walker\n")

	send(model, typed("wal")...)
	want := theme.Selected.Render("…") + theme.Selected.Render("/") + theme.SelectedMatch.Render("wal") +
		theme.Selected.Render("ker")
	if content := model.View().Content; !strings.Contains(content, want) {
		t.Errorf("View() does not contain the cut entry %q:\n%q", want, content)
	}
}

func TestViewJumpListCutsLongLastPartFromRight(t *testing.T) {
	model := newJumpListModel(t, fakeJumps{{Name: "~/p/url-highlight-domain-updater", Path: "/p/url-highlight-domain-updater"}})
	theme := model.config.Theme
	model.Update(tea.WindowSizeMsg{Width: 15, Height: testHeight})

	send(model, typed("url")...)

	assertView(t, model, "\n ▌…url-highlig…\n")
	want := theme.Selected.Render("…") + theme.SelectedMatch.Render("url")
	if content := model.View().Content; !strings.Contains(content, want) {
		t.Errorf("View() does not contain the cut entry %q:\n%q", want, content)
	}
}

func TestViewJumpListFitsNarrowWidth(t *testing.T) {
	jumps := fakeJumps{{Name: "~/projects/walker", Path: "/projects/walker"}, {Name: "~/é/日本", Path: "/x/日本"}}
	for width := 1; width <= 20; width++ {
		model := newJumpListModel(t, jumps)
		model.Update(tea.WindowSizeMsg{Width: width, Height: testHeight})

		for i, line := range strings.Split(model.View().Content, "\n") {
			if got := ansi.StringWidth(line); got > width {
				t.Errorf("width %d, line %d width = %d: %q", width, i, got, ansi.Strip(line))
			}
		}
	}
}

func TestViewJumpListOpened(t *testing.T) {
	model := newJumpListModel(t, testJumps)
	model.config.Home = "/home"

	send(model, keyEnter)

	assertView(t, model, " ▌~")
	assertView(t, model, "↵ select  ← back  esc cancel")
}
