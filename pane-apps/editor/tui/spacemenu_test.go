package tui_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/draw"
)

// On a low screen the `?` list takes more columns instead of losing its last
// rows: every key of the file tree is on the screen at 80x20, in both
// languages.
func TestKeyHelpFitsALowScreen(t *testing.T) {
	for _, lang := range []dict.Lang{dict.En, dict.Ja} {
		a := newTestApp(t, "x\n")
		dict.SetLang(lang)
		a.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
		inside(a).Stage.ShowSide(true)
		a.core.SetFocus(core.FocusExplorer)
		keys(a, "?")
		title, items, ok := a.core.KeyHelp()
		if !ok {
			t.Fatal("? did not open the list")
		}
		lines := strings.Split(ansi.Strip(a.render()), "\n")
		top := -1
		for i, l := range lines {
			if strings.Contains(l, strings.TrimSpace(title.String())) {
				top = i
			}
		}
		if top < 0 {
			t.Fatalf("%s: the heading is not on the screen:\n%s", lang, strings.Join(lines, "\n"))
		}
		block := " " + strings.Join(lines[top+1:len(lines)-1], " ") + " "
		for _, it := range items {
			if !strings.Contains(block, " "+core.KeyName(it.Key)+" ") {
				t.Errorf("%s: %s is not on the screen:\n%s", lang, core.KeyName(it.Key), strings.Join(lines, "\n"))
			}
		}
	}
	dict.SetLang(dict.Ja) // the language of the other tests
}

// The guide tells a group (its key opens another level) from a leaf (its key
// runs something): a group's label ends with " ›", as in kisui-terminal.
func TestMenuMarksGroups(t *testing.T) {
	a := newTestApp(t, "x\n")
	inside(a).EditKeys.EnterSpace("")
	_, items, _ := a.core.SpaceMenu().Guide()
	box := ansi.Strip(strings.Join(boxOf(t, a, core.PopupMenu).Rows, "\n"))
	for _, it := range items {
		label := it.Label(dict.Current())
		marked := strings.Contains(box, label+draw.GroupMark)
		if it.Group != marked {
			t.Errorf("%s (%q): group=%v, marked=%v", it.Key, label, it.Group, marked)
		}
	}
	var groups int
	for _, it := range items {
		if it.Group {
			groups++
		}
	}
	if groups == 0 || groups == len(items) {
		t.Fatalf("groups %d of %d: the first level has both", groups, len(items))
	}
}
