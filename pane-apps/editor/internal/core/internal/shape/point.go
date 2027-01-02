package shape

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
)

// Point is the bubble of the pointing cur, rows high with its borders, in a pane of
// text w cells wide.
func Point(cur *agent.Pointer, at view.AtText, rows, w int) view.Popup {
	cols := agent.TextW(w)
	var lines []textline.Line
	for i, s := range cur.Shown(cols, rows-2) { // without the borders
		lines = append(lines, textline.Plain(i, []style.Span{view.Say(s, "")}))
	}
	keys := HintsIn(cur.Hint)
	return view.Popup{
		Name: view.PopupPoint, At: at, Title: Say(cur.Title), More: "", Fields: nil,
		Body: []view.View{ReadText("", lines, 0, len(lines), cols, len(lines))}, Hint: " " + HintLine(keys, KeyThenName, "  ") + " ", Keys: keys, From: NoHint, Sections: nil,
	}
}
