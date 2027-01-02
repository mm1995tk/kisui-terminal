package tui_test

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/draw"
)

// bad is text from a language server, gh or an agent with control
// characters in it.
const bad = "x\x1b[8mhidden\u009b"

// badPopup is the popup called name as it is drawn after open filled it with bad.
func badPopup(t *testing.T, name core.PopupName, open func(a *testApp)) []string {
	t.Helper()
	a := newTestApp(t, "foo\n")
	open(a)
	return boxOf(t, a, name).Rows
}

// A control character in text from a language server, gh or an agent is drawn
// as a visible stand-in wherever the text shows.
func TestControlCharsFromOtherProgramsAreDrawnVisibly(t *testing.T) {
	info := core.PrInfo{
		Number:      1,
		Title:       bad,
		State:       bad,
		BaseRefName: bad,
		ID:          "",
		URL:         "",
		HeadRefOid:  "",
		HeadRefName: "",
		IsDraft:     false,
		Author: struct {
			Login string "json:\"login\""
		}{Login: ""},
		Host: "",
	}
	pr := &info
	pr.Author.Login = bad
	thread := core.PrThread{
		ID:       "T",
		Path:     "a.txt",
		Lines:    core.PrLineRange(core.PrHead, 0, 1),
		Comments: []core.PrComment{{Author: bad, Body: bad, Created: time.Time{}}},
		File:     false,
		Resolved: false,
		Outdated: false,
		Pending:  false,
	}
	cases := map[string][]string{
		"hover": badPopup(t, core.PopupHover, func(a *testApp) { *coretest.HoverParts(inside(a).LspUI).Text = bad }),
		"point bubble": badPopup(t, core.PopupPoint, func(a *testApp) {
			point(t, a, a.core.Facts().Cur.Text().Path(), "1", bad)
		}),
		"completion": badPopup(t, core.PopupCompletion, func(a *testApp) {
			inside(a).EditKeys.StartInsert()
			b := a.core.Facts().Cur.Text().Buf
			a.core.HandleEvent(coretest.Completed(b, b.Cur, []core.CompletionItem{{
				Label: bad, Detail: bad, Kind: 0, InsertText: "", FilterText: "", SortText: "", TextEdit: nil, InsertTextFormat: 0,
			}}))
		}),
		"palette item": badPopup(t, core.PopupPalette, func(a *testApp) {
			items := []core.PaletteItem{{Label: core.MsgS(bad), Detail: core.MsgS(bad), About: nil}}
			inside(a).Pal.Pick(core.MsgS("t"), items, func(int) []core.Effect { return nil })
		}),
		"review card": badPopup(t, core.PopupCard, func(a *testApp) {
			inside(a).Review.OpenOnMark(&thread, "a.txt", false)
		}),
		"comment title": badPopup(t, core.PopupComposer, func(a *testApp) {
			inside(a).Review.Compose(core.MsgS(bad), "", nil, nil)
		}),
		"proposal": badPopup(t, core.PopupProposal, func(a *testApp) {
			inside(a).Proposals.Add("x", a.core.Facts().Cur.Text().Path(), "foo\n", bad+"\n")
		}),
		"compare bar":   {draw.Bar(prDiff(t, pr).Head[0], 300)},
		"changes error": draw.Tree(prDiff(t, pr).Side.(core.Split).Second.(core.Tree), 60, 2, false),
		"diagnostic": draw.Text(textOf(1, core.SideNone, core.PaneLine{
			Spans: []core.Span{{
				Text:      "code",
				Style:     "",
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}},
			Diag: []core.LineDiagnostic{{
				Severity: core.SeverityError,
				Message:  bad,
				Start:    0,
				End:      0,
				Cont:     false,
			}},
			No:     0,
			Marks:  nil,
			Guides: nil,
			Bright: nil,
			Blank:  false,
			Words:  nil,
			Indent: 0,
			Dim:    false,
			Point:  false,
			Right:  nil,
			Rule:   false,
			Note:   "",
		}), 80, 1, nil),
	}
	for name, rows := range cases {
		got := strings.Join(rows, "\n")
		if strings.Contains(got, "\x1b[8mhidden") || strings.Contains(got, "\u009b") {
			t.Errorf("%s: a control character reached the screen: %q", name, got)
		}
		if !strings.Contains(got, "␛[8mhidden") {
			t.Errorf("%s: no stand-in: %q", name, got)
		}
	}
}

// prDiff is the screen in diff mode against pr, whose changes could not be
// read.
func prDiff(t *testing.T, pr *core.PrInfo) core.Screen {
	t.Helper()
	a := mustNew(t.TempDir(), "")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	*coretest.DiffParts(inside(a).Desk.Diff()).On, *coretest.DiffParts(inside(a).Desk.Diff()).Base, *coretest.DiffParts(inside(a).Desk.Diff()).Pr, *coretest.DiffParts(inside(a).Desk.Diff()).Err = true, core.BasePR, pr, core.MsgS(bad)
	a.settle()
	return a.core.Screen(a.room())
}
