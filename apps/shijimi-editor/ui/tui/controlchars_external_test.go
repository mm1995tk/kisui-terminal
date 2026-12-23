package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
)

// bad is text from a language server, gh or an agent with control
// characters in it.
const bad = "x\x1b[8mhidden\u009b"

// A control character in text from a language server, gh or an agent is drawn
// as a visible stand-in wherever the text shows.
func TestControlCharsFromOtherProgramsAreDrawnVisibly(t *testing.T) {
	line := screen.Line{
		Spans: []screen.Span{{
			Text:      bad,
			Style:     "",
			Bg:        "",
			Bold:      false,
			Italic:    false,
			Underline: false,
			Strike:    false,
			Link:      "",
		}},
		No:     0,
		Marks:  nil,
		Diag:   nil,
		Guides: nil,
		Bright: nil,
		Blank:  false,
		Words:  nil,
		Indent: 0,
		Band:   "",
		Dim:    false,
		Rule:   false,
		Point:  false,
		Note:   "",
		Head:   nil,
	}
	ov := screen.Overlay{
		Title:     msg.S(bad),
		Hint:      msg.S(bad),
		Lines:     []screen.Line{line},
		Kind:      "",
		Pane:      "",
		At:        nil,
		Items:     nil,
		Active:    0,
		Field:     nil,
		View:      nil,
		CopyLabel: msg.Msg{Key: "", Args: nil},
		Images:    nil,
		Compose:   nil,
	}
	item := screen.Item{
		Label:   msg.S(bad),
		Detail:  msg.S(bad),
		Kind:    msg.S(bad),
		Matched: nil,
		Group:   false,
	}
	card := ov
	viewport := screen.Viewport{
		Rows:  1,
		Cols:  30,
		Total: 1,
		Top:   0,
		Left:  0,
	}
	card.View = &viewport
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

	viewport2 := screen.Viewport{
		Cols:  30,
		Top:   0,
		Rows:  0,
		Left:  0,
		Total: 0,
	}
	compose := screen.Compose{
		Text:         "",
		Cursor:       screen.Pos{Line: 0, Col: 0},
		PreviewLabel: msg.Msg{Key: "", Args: nil},
	}
	cases := map[string][]string{
		"hover":        draw.Hover(withHint(core.NewHoverView(bad, nil, 40, 10, false).Overlay(0, 0, -1), bad), nil, false),
		"signature":    draw.Signature(ov, 80),
		"point bubble": draw.PointBubble(ov, 40),
		"completion": draw.Completion(screen.Overlay{
			Items:     []screen.Item{item},
			Kind:      "",
			Pane:      "",
			At:        nil,
			Title:     msg.Msg{Key: "", Args: nil},
			Lines:     nil,
			Active:    0,
			Field:     nil,
			View:      nil,
			Hint:      msg.Msg{Key: "", Args: nil},
			CopyLabel: msg.Msg{Key: "", Args: nil},
			Images:    nil,
			Compose:   nil,
		}),
		"palette item": {draw.RenderItem(item, 80, false)},
		"trust": draw.Trust(screen.Overlay{
			Title:     msg.S(bad),
			Hint:      msg.S(bad),
			Lines:     []screen.Line{line},
			Kind:      "",
			Pane:      "",
			At:        nil,
			Items:     nil,
			Active:    0,
			Field:     nil,
			View:      nil,
			CopyLabel: msg.Msg{Key: "", Args: nil},
			Images:    nil,
			Compose:   nil,
		}, 60, 10),
		"review card": draw.Card(card, a.core.Previews.Image),
		"comment title": draw.Composer(screen.Overlay{
			Title:     msg.S(bad),
			Hint:      msg.S(bad),
			View:      &viewport2,
			Compose:   &compose,
			Kind:      "",
			Pane:      "",
			At:        nil,
			Lines:     nil,
			Items:     nil,
			Active:    0,
			Field:     nil,
			CopyLabel: msg.Msg{Key: "", Args: nil},
			Images:    nil,
		}, nil, a.core.Previews.Image),
		"compare bar": {draw.CompareBar(bad, pr, core.RightWork, 300)},
		"changes error": draw.Changes(core.ChangesList{
			Err:     msg.S(bad),
			Files:   0,
			PR:      false,
			Viewed:  0,
			Base:    "",
			Top:     0,
			Total:   0,
			Loading: false,
			Rows:    nil,
		}, 60, 2, false, false),
		"diagnostic": draw.TextPane(screen.Pane{Kind: screen.KindText, Viewport: screen.Viewport{
			Rows:  1,
			Cols:  60,
			Top:   0,
			Left:  0,
			Total: 0,
		},
			Lines: []screen.Line{{
				Spans: []screen.Span{{
					Text:      "code",
					Style:     "",
					Bg:        "",
					Bold:      false,
					Italic:    false,
					Underline: false,
					Strike:    false,
					Link:      "",
				}},
				Diag: []screen.Diagnostic{{
					Severity: screen.SeverityError,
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
				Band:   "",
				Dim:    false,
				Rule:   false,
				Point:  false,
				Note:   "",
				Head:   nil,
			}},
			ID: "",
			Title: screen.Title{
				Text:     "",
				Dirty:    false,
				ReadOnly: false,
				Peer:     "",
				Copy:     false,
				Copied:   false,
				Added:    0,
				Deleted:  0,
				Note:     msg.Msg{Key: "", Args: nil},
				NoteWarn: false,
			},
			CurLine:    0,
			Cursors:    nil,
			Selections: nil,
			Image:      nil,
			Caption:    msg.Msg{Key: "", Args: nil},
			Diff:       nil,
			Preview:    nil,
			Dim:        false,
		},
			80, 1, core.EditorOpts{
				IndentGuides: false,
				Focused:      false,
				Query:        "",
				CursorColor:  "",
				Relative:     false,
				GutterMark:   nil,
			}),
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

func withHint(ov screen.Overlay, hint string) screen.Overlay {
	ov.Hint = msg.S(hint)
	return ov
}
