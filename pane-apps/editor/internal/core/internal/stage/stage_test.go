package stage_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
)

// asked is a UI that keeps what it is asked.
type asked struct{ calls []string }

func (u *asked) note(what string, about any) { u.calls = append(u.calls, fmt.Sprint(what, " ", about)) }

func (u *asked) ShowSide(on bool)    { u.note("side", on) }
func (u *asked) ShowTerm(on bool)    { u.note("term", on) }
func (u *asked) TermFocus(on bool)   { u.note("keys to term", on) }
func (u *asked) TermToggle()         { u.note("toggle", "term") }
func (u *asked) TermRun(line string) { u.note("run", line) }
func (u *asked) TermPaste(s string)  { u.note("paste", s) }

// laid is the layout with the side bar or the terminal panel shown, or with a terminal in a
// pane of its own.
func laid(side, term, inPane bool) frame.Layout {
	return frame.Layout{SideShown: side, TermShown: term, ExplorerShare: 0, ResizeMode: false, TermInPane: inPane}
}

// on is a stage whose keys are in f, laid out as l.
func on(f regions.Focus, l frame.Layout, single bool) (stage.Stage, *asked) {
	r, ui := regions.Start(f), new(asked)
	r.LaidOut(l)
	return stage.Stage{Regions: &r, UI: ui, Single: single}, ui
}

func TestSingleFileModeHasOnlyTheEditor(t *testing.T) {
	s, ui := on(regions.FocusEditor, laid(false, false, false), true)
	s.ToggleSide()
	s.ToggleTerm()
	if len(ui.calls) != 0 {
		t.Errorf("the screen is asked for %q", ui.calls)
	}
	s.Focus(regions.FocusExplorer)
	if f := s.Regions.Focus(); f != regions.FocusEditor {
		t.Errorf("the keys went to %v", f)
	}
	if want := []string{"keys to term false"}; !slices.Equal(ui.calls, want) {
		t.Errorf("the screen is asked for %q, want %q", ui.calls, want)
	}
}

// The keys do not stay in a side bar that is hidden, and stay in the editor beside it.
func TestHiddenSideBarHasNoKeys(t *testing.T) {
	for f, want := range map[regions.Focus]regions.Focus{
		regions.FocusExplorer: regions.FocusEditor, regions.FocusChanges: regions.FocusEditor, regions.FocusTerminal: regions.FocusTerminal,
	} {
		s, _ := on(f, laid(true, false, false), false)
		s.ToggleSide()
		if got := s.Regions.Focus(); got != want || s.Regions.Layout().SideShown {
			t.Errorf("from %v: the keys are in %v, want %v", f, got, want)
		}
	}
}

func TestTerminalTakesTheKeysWhenItIsShown(t *testing.T) {
	panel, shown, pane := laid(false, false, false), laid(false, true, false), laid(false, false, true)
	for _, c := range []struct {
		name  string
		from  regions.Focus
		at    frame.Layout
		do    func(s stage.Stage)
		focus regions.Focus
		want  []string
	}{
		{name: "shown", from: regions.FocusEditor, at: panel, do: stage.Stage.ToggleTerm, focus: regions.FocusTerminal, want: []string{"term true", "keys to term true"}},
		{name: "shown already", from: regions.FocusEditor, at: shown, do: stage.Stage.ToggleTerm, focus: regions.FocusTerminal, want: []string{"term true", "keys to term true"}},
		{name: "hidden", from: regions.FocusTerminal, at: shown, do: stage.Stage.ToggleTerm, focus: regions.FocusEditor, want: []string{"term false", "keys to term false"}},
		{name: "a pane of its own", from: regions.FocusEditor, at: pane, do: stage.Stage.ToggleTerm, focus: regions.FocusEditor, want: []string{"toggle term"}},
		{name: "run", from: regions.FocusEditor, at: panel, do: func(s stage.Stage) { s.Run("ls") }, focus: regions.FocusTerminal, want: []string{"term true", "keys to term true", "run ls"}},
		{name: "run in a pane of its own", from: regions.FocusEditor, at: pane, do: func(s stage.Stage) { s.Run("ls") }, focus: regions.FocusEditor, want: []string{"run ls"}},
		{name: "hide a pane of its own", from: regions.FocusEditor, at: pane, do: func(s stage.Stage) { s.Run("hide") }, focus: regions.FocusEditor, want: []string{"term false"}},
		{name: "paste", from: regions.FocusExplorer, at: panel, do: func(s stage.Stage) { s.Paste("a.txt") }, focus: regions.FocusTerminal, want: []string{"term true", "keys to term true", "paste a.txt"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, ui := on(c.from, c.at, false)
			c.do(s)
			if got := s.Regions.Focus(); got != c.focus {
				t.Errorf("the keys are in %v, want %v", got, c.focus)
			}
			if !slices.Equal(ui.calls, c.want) {
				t.Errorf("the screen is asked for %q, want %q", ui.calls, c.want)
			}
		})
	}
}
