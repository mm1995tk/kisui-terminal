package shape

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Welcome is the first screen, in the room r, while no file is open.
func Welcome(r frame.PaneRoom) view.Text {
	const title = "shijimi"
	var hints []view.Hint
	rows := []style.Span{view.Loud(title, style.StyleHeading), view.Say("", "")}
	for _, key := range []dict.Sentence{
		dict.Dict.WelcomeOpenFile, dict.Dict.WelcomePalette, dict.Dict.WelcomeTree, dict.Dict.WelcomeDiffPR, dict.Dict.WelcomeDiffHead, dict.Dict.WelcomeTerminal, dict.Dict.WelcomeQuit,
	} {
		for _, h := range HintsIn(msg.T(key)) {
			hints = append(hints, h)
			rows = append(rows, view.Say(cells.Fit(h.Key, 14)+h.Name, style.StyleDim))
		}
	}
	lines := make([]textline.Line, r.Rows)
	for i := range lines {
		lines[i] = textline.Plain(i, nil)
	}
	top := max(0, (r.Rows-len(rows))/2)
	for i, s := range rows {
		if top+i >= r.Rows {
			break
		}
		pad := max(0, (r.Cols-34)/2)
		if i == 0 {
			pad = max(0, (r.Cols-ansi.StringWidth(s.Text))/2)
		}
		s.Text = ansi.Truncate(strings.Repeat(" ", pad)+s.Text, r.Cols, "…")
		lines[top+i].Spans = []style.Span{s}
	}
	start := view.Start{Title: title, Keys: hints}
	return view.Text{
		ID:     "",
		Head:   TitleBar(nil, true, false),
		View:   style.Viewport{Top: 0, Rows: r.Rows, Cols: r.Cols, Left: 0, Total: r.Rows},
		From:   0,
		Lines:  lines,
		Edit:   nil,
		Side:   view.SideNone,
		Dim:    false,
		Images: nil,
		Bar:    nil,
		Start:  &start,
	}
}
