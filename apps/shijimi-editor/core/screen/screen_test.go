package screen

import (
	"encoding/json"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/msg"
)

func TestJSONRoundTrip(t *testing.T) {
	in := Pane{
		ID: "p1", Kind: KindText, Viewport: Viewport{
			Rows:  10,
			Cols:  80,
			Top:   0,
			Left:  0,
			Total: 0,
		},
		Lines: []Line{{
			No: 0,
			Spans: []Span{{
				Text:      "func",
				Style:     StyleSyntaxKeyword,
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}},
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
		}},
		Cursors: []Pos{{Line: 0, Col: 2}},
		Title: Title{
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
		Selections: nil,
		Image:      nil,
		Caption:    msg.Msg{Key: "", Args: nil},
		Diff:       nil,
		Preview:    nil,
		Dim:        false,
	}
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	var out Pane
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if out.Lines[0].Spans[0].Style != StyleSyntaxKeyword || out.Cursors[0].Col != 2 {
		t.Fatalf("round trip lost data: %s", b)
	}
}
