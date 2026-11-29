package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
)

func TestMenuOverlay(t *testing.T) {
	a := newTestApp(t, "x\n")
	a.Pending = " "
	title, items, ok := a.SpaceMenu()
	if !ok {
		t.Fatal("no guide after Space")
	}
	ov := core.MenuOverlay(title, items)
	if ov.Kind != screen.OverlayMenu || tr(ov.Title) != " Space" || ov.Pane != "" || ov.At != nil || len(ov.Items) != len(items) {
		t.Fatalf("overlay = %+v", ov)
	}
	if got := ov.Items[0]; tr(got.Detail) != items[0].Key || tr(got.Label) != i18n.T(items[0].Label) {
		t.Errorf("item = %+v", got)
	}
	if drawMenu(core.MenuOverlay(msg.S("t"), nil), 80, 30) != nil {
		t.Error("empty menu should draw nothing")
	}
	if box := drawMenu(ov, 80, 30); len(box) < 2 {
		t.Errorf("box = %q", box)
	}
}

// On a low screen the `?` list takes more columns instead of losing its last
// rows: every key of the file tree is on the screen at 80x20, in both
// languages.
func TestKeyHelpFitsALowScreen(t *testing.T) {
	for _, lang := range []string{i18n.English, i18n.Japanese} {
		a := newTestApp(t, "x\n")
		i18n.SetLang(lang)
		a.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
		a.SetSide(true)
		a.SetFocus(core.FocusExplorer)
		keys(a, "?")
		title, items, ok := a.KeyHelp()
		if !ok {
			t.Fatal("? did not open the list")
		}
		lines := strings.Split(ansi.Strip(a.render()), "\n")
		top := -1
		for i, l := range lines {
			if strings.Contains(l, strings.TrimSpace(tr(title))) {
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
	i18n.SetLang(i18n.Japanese) // the language of the other tests
}
