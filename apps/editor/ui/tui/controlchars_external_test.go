package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/draw"
)

// bad is text from a language server, gh or an agent with control
// characters in it.
const bad = "x\x1b[8mhidden\u009b"

// A control character in text from a language server, gh or an agent is drawn
// as a visible stand-in wherever the text shows.
func TestControlCharsFromOtherProgramsAreDrawnVisibly(t *testing.T) {
	line := core.Line{
		Spans: []core.Span{{
			Text:      bad,
			Style:     "",
			Bg:        "",
			Bold:      false,
			Italic:    false,
			Underline: false,
			Strike:    false,
			Link:      "",
		}},
		No: 0,
	}
	ov := core.Overlay{
		Title:  core.MsgS(bad),
		Hint:   core.MsgS(bad),
		Lines:  []core.Line{line},
		Kind:   "",
		Pane:   "",
		At:     nil,
		Items:  nil,
		Active: 0,
		Field:  nil,
		View:   nil,
	}
	item := core.Item{
		Label:   core.MsgS(bad),
		Detail:  core.MsgS(bad),
		Kind:    core.MsgS(bad),
		Matched: nil,
		Group:   false,
	}
	viewport := core.Viewport{
		Rows:  1,
		Cols:  30,
		Total: 1,
		Top:   0,
		Left:  0,
	}
	card := core.CardOverlay{
		Title:  core.MsgS(bad),
		Hint:   core.MsgS(bad),
		Lines:  []core.Line{line},
		Kind:   "",
		Pane:   "",
		At:     nil,
		Items:  nil,
		Active: 0,
		Field:  nil,
		View:   &viewport,
		Images: nil,
	}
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
	a := mustNew(t.TempDir(), "")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	viewport2 := core.Viewport{
		Cols:  30,
		Top:   0,
		Rows:  0,
		Left:  0,
		Total: 0,
	}
	compose := core.Compose{
		Text:         "",
		Cursor:       core.Pos{Row: 0, Col: 0},
		PreviewLabel: core.Msg{Key: "", Args: nil},
	}
	cases := map[string][]string{
		"hover":        draw.Hover(withHint(core.NewHoverView(bad, nil, 40, 10, false).Overlay(0, 0, -1), bad), nil, false),
		"signature":    draw.Signature(ov, 80),
		"point bubble": draw.PointBubble(ov, 40),
		"completion": draw.Completion(core.Overlay{
			Items:  []core.Item{item},
			Kind:   "",
			Pane:   "",
			At:     nil,
			Title:  core.Msg{Key: "", Args: nil},
			Lines:  nil,
			Active: 0,
			Field:  nil,
			View:   nil,
			Hint:   core.Msg{Key: "", Args: nil},
		}),
		"palette item": {draw.RenderItem(item, 80, false)},
		"trust": draw.Trust(core.Overlay{
			Title:  core.MsgS(bad),
			Hint:   core.MsgS(bad),
			Lines:  []core.Line{line},
			Kind:   "",
			Pane:   "",
			At:     nil,
			Items:  nil,
			Active: 0,
			Field:  nil,
			View:   nil,
		}, 60, 10),
		"review card": draw.Card(card, a.core.Previews.Image),
		"comment title": draw.Composer(core.ComposerOverlay{
			Title:   core.MsgS(bad),
			Hint:    core.MsgS(bad),
			View:    &viewport2,
			Kind:    "",
			Pane:    "",
			At:      nil,
			Lines:   nil,
			Items:   nil,
			Active:  0,
			Field:   nil,
			Images:  nil,
			Compose: compose,
		}, nil, a.core.Previews.Image),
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

func withHint(ov core.HoverOverlay, hint string) core.HoverOverlay {
	ov.Hint = core.MsgS(hint)
	return ov
}

// prDiff is the screen in diff mode against pr, whose changes could not be
// read.
func prDiff(t *testing.T, pr *core.PrInfo) core.Screen {
	t.Helper()
	a := mustNew(t.TempDir(), "")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	a.core.Gd.On, a.core.Gd.Base, a.core.Gd.Pr, a.core.Gd.Err = true, core.BasePR, pr, core.MsgS(bad)
	return a.core.Screen(a.room(a.layout()))
}
