package lspui

import (
	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/lspdata"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/popup"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/style"
)

// SignatureOverlay is the signature help h as a popup.Overlay: one line, the
// signature with the active parameter in its own span, anchored at at (nil:
// nowhere) of the pane pane.
func SignatureOverlay(h *lspdata.SignatureHelp, pane string, at *buffer.Pos) popup.Overlay {
	rs := []rune(h.Label)
	pre, hi, post := rs, []rune(nil), []rune(nil)
	if h.ParamStart >= 0 && h.ParamEnd <= len(rs) && h.ParamStart < h.ParamEnd {
		pre, hi, post = rs[:h.ParamStart], rs[h.ParamStart:h.ParamEnd], rs[h.ParamEnd:]
	}
	var spans []style.Span
	for _, sp := range []style.Span{{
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
		Style:     style.StylePaletteHi,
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
	ln := style.Line{
		No:    0,
		Spans: spans,
	}
	return popup.Overlay{
		Kind:   popup.OverlaySignature,
		Lines:  []style.Line{ln},
		Pane:   pane,
		At:     at,
		Title:  msg.Msg{Key: "", Args: nil},
		Items:  nil,
		Active: 0,
		Field:  nil,
		View:   nil,
		Hint:   msg.Msg{Key: "", Args: nil},
	}
}
