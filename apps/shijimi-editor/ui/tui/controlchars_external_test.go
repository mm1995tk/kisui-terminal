package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// bad is text from a language server, gh or an agent with control
// characters in it.
const bad = "x\x1b[8mhidden\u009b"

// A control character in text from a language server, gh or an agent is drawn
// as a visible stand-in wherever the text shows.
func TestControlCharsFromOtherProgramsAreDrawnVisibly(t *testing.T) {
	line := screen.Line{Spans: []screen.Span{{Text: bad}}}
	ov := screen.Overlay{Title: msg.S(bad), Hint: msg.S(bad), Lines: []screen.Line{line}}
	item := screen.Item{Label: msg.S(bad), Detail: msg.S(bad), Kind: msg.S(bad)}
	card := ov
	card.View = &screen.Viewport{Rows: 1, Cols: 30, Total: 1}
	pr := &core.PrInfo{Number: 1, Title: bad, State: bad, BaseRefName: bad}
	pr.Author.Login = bad
	a := mustNew(t.TempDir(), "")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	cases := map[string][]string{
		"hover":         drawHover(withHint(core.NewHoverView(bad, nil, 40, 10, false).Overlay(0, 0, -1), bad), nil, false),
		"signature":     drawSignature(ov, 80),
		"point bubble":  drawPointBubble(ov, 40),
		"completion":    drawCompletion(screen.Overlay{Items: []screen.Item{item}}),
		"palette item":  {renderItem(item, 80, false)},
		"trust":         drawTrust(screen.Overlay{Title: msg.S(bad), Hint: msg.S(bad), Lines: []screen.Line{line}}, 60, 10),
		"review card":   a.drawCard(card),
		"comment title": a.drawComposer(screen.Overlay{Title: msg.S(bad), Hint: msg.S(bad), View: &screen.Viewport{Cols: 30}, Compose: &screen.Compose{}}, nil),
		"agent panel": drawAgent(core.AgentPanel{
			Count: 1, Items: []core.AgentOffer{{Title: bad, Detail: bad}}, Started: true, Name: bad,
			Perms: [][]string{{bad}}, Hint: bad,
		}, 60, 12, false),
		"compare bar":   {drawCompareBar(bad, pr, core.RightWork, 300)},
		"changes error": drawChanges(core.ChangesList{Err: msg.S(bad)}, 60, 2, false, false),
		"diagnostic": drawTextPane(screen.Pane{Kind: screen.KindText, Viewport: screen.Viewport{Rows: 1, Cols: 60},
			Lines: []screen.Line{{Spans: []screen.Span{{Text: "code"}}, Diag: []screen.Diagnostic{{Severity: screen.SeverityError, Message: bad}}}}},
			80, 1, core.EditorOpts{}),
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
