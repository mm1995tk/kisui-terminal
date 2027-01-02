package state_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/state"
)

// editor is a State and the front end that draws it.
type editor struct {
	*state.State
	front *testFront
}

// testFront is the front end a State is tested with: a screen of a given size
// whose layout is worked out the plain way (a sidebar, the editor, a panel
// under it), with no terminal behind it. What draws it in the program is
// tui.App; its layout is tested there.
type testFront struct {
	c           *state.State
	w, h        int
	side, term  bool
	resize      bool
	clip        string
	reads       []int // the reads of the clipboard that were asked for
	selCopied   int
	urls        []event.URLToOpen
	exited      bool
	left        []byte // what Restart was given
	termKeys    []keys.Key
	termRuns    []string
	termPasted  []string
	termFocused bool
	termClosed  bool
	termToggled int
	inPane      bool   // the terminal is a pane outside the UI (Layout.TermInPane)
	termShows   string // what ShowTerm was last told while inPane
}

// testFront is also the Port, recording what the core asks of the UI.
func (f *testFront) WriteClipboard(s string)   { f.clip = s }
func (f *testFront) ReadClipboard(n int)       { f.reads = append(f.reads, n) }
func (f *testFront) OpenURL(u event.URLToOpen) { f.urls = append(f.urls, u) }
func (f *testFront) Exit()                     { f.exited = true }
func (f *testFront) Restart(left []byte)       { f.left = left }

func (f *testFront) ShowSide(on bool) { f.side = on; f.push() }
func (f *testFront) ShowTerm(on bool) {
	if f.inPane {
		f.termShows = map[bool]string{true: "show", false: "hide"}[on]
		return
	}
	f.term = on
	f.push()
}

func (f *testFront) TermFocus(on bool)           { f.termFocused = on }
func (f *testFront) TermKey(k keys.Key)          { f.termKeys = append(f.termKeys, k) }
func (f *testFront) TermToggle()                 { f.termToggled++ }
func (f *testFront) TermRun(line string)         { f.termRuns = append(f.termRuns, line) }
func (f *testFront) TermPaste(s string)          { f.termPasted = append(f.termPasted, s) }
func (f *testFront) TermCd(string)               {}
func (f *testFront) TermClose()                  { f.termClosed = true }
func (f *testFront) ImageClosed(uint32)          {}
func (f *testFront) StartResize()                { f.resize = true; f.push() }
func (f *testFront) ResizeKey(string)            {}
func (f *testFront) ResetPanes()                 {}
func (f *testFront) SetPalette(t *theme.Theme)   { theme.Activate(t) }
func (f *testFront) Text(m msg.Msg) string       { return m.String() }
func (f *testFront) ConfigRead(*settings.Config) {}
func (f *testFront) SelectionCopied()            { f.selCopied++ }

// sideW is the sidebar's width and rightW the editor area's.
func (f *testFront) sideW() int {
	if !f.side {
		return 0
	}
	return frame.Clamp(f.w/5, 18, 36)
}

func (f *testFront) rightW() int {
	if f.side {
		return max(0, f.w-f.sideW()-1)
	}
	return f.w
}

// sizes is what the UI would hand the core: the sizes of the plain layout.
func (f *testFront) sizes() frame.Sizes {
	return frame.Sizes{
		ScreenW:      f.w,
		ScreenH:      f.h,
		EditRows:     f.editRows(),
		EditorCols:   f.rightW(),
		TextCols:     f.rightW(),
		DiffBaseCols: 0, PopupPad: 0, PopupPadCols: 0,
	}
}

// push hands the core the layout and, once there is a screen, the sizes now.
func (f *testFront) push() {
	if f.c == nil {
		return
	}
	f.c.Regions().SetLayout(frame.Layout{
		SideShown:     f.side,
		TermShown:     f.term,
		ResizeMode:    f.resize,
		TermInPane:    f.inPane,
		ExplorerShare: 0,
	})
	if f.w > 0 {
		f.c.Regions().SetSizes(f.sizes())
	}
}

// resized is a window of w x h cells: the core is told the sizes as an Input.
func resized(a *editor, w, h int) {
	f := a.front
	f.w, f.h = w, h
	a.Update(f.sizes())
}

func (f *testFront) editRows() int {
	top, editY := 0, 1
	if f.c.Facts().DiffOn {
		top = 1
	}
	editY += top
	if f.c.Facts().FindOpen {
		editY++
	}
	panelH := 0
	if f.term {
		panelH = frame.Clamp((f.h-1)*2/5, 6, max(6, f.h-8))
	}
	return max(0, top+f.c.SideBar().BodyH()-editY-panelH)
}

// newTestCore is a State rooted at dir, drawn by a testFront of w x h cells.
func newTestCore(t testing.TB, dir, file string, w, h int) (*editor, *testFront) {
	t.Helper()
	testFront2 := testFront{
		left:        nil,
		w:           w,
		h:           h,
		side:        true,
		c:           nil,
		term:        false,
		resize:      false,
		clip:        "",
		reads:       nil,
		selCopied:   0,
		urls:        nil,
		exited:      false,
		termKeys:    nil,
		termRuns:    nil,
		termPasted:  nil,
		termFocused: false,
		termClosed:  false,
		termToggled: 0,
		inPane:      false,
		termShows:   "",
	}
	f := &testFront2
	c, _ := state.New(f, dir, file, testBuild())
	f.c = c
	f.push()
	return &editor{State: c, front: f}, f
}

// newCoreAt is a State rooted at dir, as New makes it, on a screen of no size
// until a test sets one (resized).
func newCoreAt(dir, file string) *editor {
	testFront2 := testFront{
		left:        nil,
		side:        true,
		c:           nil,
		w:           0,
		h:           0,
		term:        false,
		resize:      false,
		clip:        "",
		reads:       nil,
		selCopied:   0,
		urls:        nil,
		exited:      false,
		termKeys:    nil,
		termRuns:    nil,
		termPasted:  nil,
		termFocused: false,
		termClosed:  false,
		termToggled: 0,
		inPane:      false,
		termShows:   "",
	}
	f := &testFront2
	c, _ := state.New(f, dir, file, testBuild())
	f.c = c
	f.push()
	return &editor{State: c, front: f}
}

// newSingleCore is NewSingle's State.
func newSingleCore(file string) (*editor, error) {
	testFront2 := testFront{
		left:        nil,
		c:           nil,
		w:           0,
		h:           0,
		side:        false,
		term:        false,
		resize:      false,
		clip:        "",
		reads:       nil,
		selCopied:   0,
		urls:        nil,
		exited:      false,
		termKeys:    nil,
		termRuns:    nil,
		termPasted:  nil,
		termFocused: false,
		termClosed:  false,
		termToggled: 0,
		inPane:      false,
		termShows:   "",
	}
	f := &testFront2
	c, err := state.NewSingle(f, file, testBuild())
	if err != nil {
		return nil, err
	}
	f.c = c
	return &editor{State: c, front: f}, nil
}

// testBuild is the Build of a UI that reads the settings the TUI and the GUI share.
func testBuild() state.Build {
	return state.Build{
		Config:  settings.Options{DirSuffix: "", Sections: nil, NoProject: false},
		Version: "",
	}
}

// errString is an error that says only the string.
type errString string

var _ error = *new(errString)

func (e errString) Error() string { return string(e) }
