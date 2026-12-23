package lspui

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/port/lsp"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// SignatureOverlay is the signature help h as a screen.Overlay: one line, the
// signature with the active parameter in its own span, anchored at at (nil:
// nowhere) of the pane pane.
func SignatureOverlay(h *lsp.SignatureHelp, pane string, at *screen.Pos) screen.Overlay {
	rs := []rune(h.Label)
	pre, hi, post := rs, []rune(nil), []rune(nil)
	if h.ParamStart >= 0 && h.ParamEnd <= len(rs) && h.ParamStart < h.ParamEnd {
		pre, hi, post = rs[:h.ParamStart], rs[h.ParamStart:h.ParamEnd], rs[h.ParamEnd:]
	}
	var spans []screen.Span
	for _, sp := range []screen.Span{{
		Text:      string(pre),
		Style:     "",
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}, {
		Text:      string(hi),
		Style:     screen.StylePaletteHi,
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}, {
		Text:      string(post),
		Style:     "",
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}} {
		if sp.Text != "" {
			spans = append(spans, sp)
		}
	}
	ln := screen.Line{
		No:     0,
		Spans:  spans,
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
	return screen.Overlay{
		Kind:      screen.OverlaySignature,
		Lines:     []screen.Line{ln},
		Pane:      pane,
		At:        at,
		Title:     msg.Msg{Key: "", Args: nil},
		Items:     nil,
		Active:    0,
		Field:     nil,
		View:      nil,
		Hint:      msg.Msg{Key: "", Args: nil},
		CopyLabel: msg.Msg{Key: "", Args: nil},
		Images:    nil,
		Compose:   nil,
	}
}
