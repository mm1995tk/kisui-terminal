package trust

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/cells"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/popup"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/style"
)

// Overlay is the question about the folder root as a popup.Overlay: the title,
// the lines that explain it (a line in StyleDim is a note), and the rows to
// pick, with Active the picked one. It has no place in a pane (the TUI centres
// it). text gives the words of a message. It changes nothing.
func (s *State) Overlay(root string, text func(msg.Msg) string) popup.Overlay {
	line := func(m msg.Msg, st style.Style) style.Line {
		if m.IsZero() {
			return style.Line{No: 0, Spans: nil}
		}
		return style.Line{No: 0, Spans: []style.Span{{
			Text:      text(m),
			Style:     st,
			Bg:        "",
			Bold:      false,
			Italic:    false,
			Underline: false,
			Strike:    false,
			Link:      "",
		}}}
	}
	lines := []style.Line{
		// the path is drawn as it is, its control characters as signs
		line(msg.S(cells.Visible(root)), style.StyleDim),
		line(msg.Msg{Key: "", Args: nil}, ""),
		line(msg.T("trust.uses"), ""),
		line(msg.T("trust.uses.project"), ""),
		line(msg.T("trust.uses.git"), ""),
		line(msg.T("trust.uses.commands"), ""),
	}
	if q := s.Ask; q != nil && q.Reason == OnPR {
		lines = append(lines, line(msg.T("trust.pr.fetch"), ""), line(msg.T("trust.pr.declined"), ""))
	} else {
		lines = append(lines, line(msg.T("trust.restricted"), ""))
	}
	lines = append(lines, line(msg.T("trust.always"), style.StyleDim))
	active := 0
	if s.Ask != nil {
		active = s.Ask.Sel
	}
	return popup.Overlay{
		Kind:  popup.OverlayTrust,
		Title: msg.T("trust.title"),
		Lines: lines,
		Items: []popup.Item{
			{
				Label:   msg.T("trust.choice.this"),
				Detail:  msg.Msg{Key: "", Args: nil},
				Kind:    msg.Msg{Key: "", Args: nil},
				Matched: nil,
				Group:   false,
			},
			{
				Label:   msg.T("trust.choice.parent", cells.Visible(filepath.Dir(root))),
				Detail:  msg.Msg{Key: "", Args: nil},
				Kind:    msg.Msg{Key: "", Args: nil},
				Matched: nil,
				Group:   false,
			},
			{
				Label:   msg.T("trust.choice.not"),
				Detail:  msg.Msg{Key: "", Args: nil},
				Kind:    msg.Msg{Key: "", Args: nil},
				Matched: nil,
				Group:   false,
			},
		},
		Hint:   msg.T("trust.hint"),
		Pane:   "",
		At:     nil,
		Active: active,
		Field:  nil,
		View:   nil,
	}
}
