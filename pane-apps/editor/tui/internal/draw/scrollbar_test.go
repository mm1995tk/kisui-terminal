package draw_test

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/coretest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

// scrolledText is a program that shows ten rows of a text with its scroll bar,
// at the top of the text first and at its end after the first frame.
type scrolledText struct{ top int }

func (m scrolledText) Init() tea.Cmd { return nil }

func (m scrolledText) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(toEnd); ok {
		return scrolledText{top: 90}, nil
	}
	return m, nil
}

func (m scrolledText) View() tea.View {
	lines := make([]core.PaneLine, 10)
	for i := range lines {
		// longer at the top, so that the rows get shorter when the bar comes
		words := strings.Repeat("a", 6-m.top/30) + " text"
		lines[i] = coretest.PlainLine(m.top+i, []core.Span{span(words, "")})
	}
	text := reading(40, m.top, 100, lines...)
	bar := core.Scroll{Total: 100, Top: m.top, Rows: 10, Marks: nil, Dim: false}
	text.Bar = &bar
	return tea.NewView(strings.Join(draw.Text(text, 40, 10, nil), "\n"))
}

type toEnd struct{}

// frames is an output that hands over each write.
type frames chan []byte

func (f frames) Write(p []byte) (int, error) {
	f <- bytes.Clone(p)
	return len(p), nil
}

// Terminal.app of macOS colors more than the last cell when characters are
// deleted (DCH) under the color of the bar, so moving the bar onto a row must
// not delete any under it.
func TestScrollBarMovesWithoutDeletingCharacters(t *testing.T) {
	out := make(frames, 64)
	p := tea.NewProgram(scrolledText{top: 0}, tea.WithInput(nil), tea.WithOutput(out),
		tea.WithWindowSize(40, 10), tea.WithEnvironment([]string{"TERM=xterm-256color", "COLORTERM=truecolor", "TTY_FORCE=1"}), tea.WithoutSignals())
	done := make(chan error, 1)
	go func() {
		_, err := p.Run()
		close(out)
		done <- err
	}()

	var moved bytes.Buffer
	first := true
	for b := range out {
		switch {
		case !first:
			moved.Write(b)
			p.Quit()
		case bytes.Contains(b, []byte("text")):
			first = false
			p.Send(toEnd{})
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if moved.Len() == 0 {
		t.Fatal("the bar did not move")
	}
	c := theme.HexRGB(theme.CBarView)
	underBar := regexp.MustCompile(fmt.Sprintf(`48;2;%d;%d;%dm\x1b\[\d*P`, c[0], c[1], c[2]))
	if del := underBar.Find(moved.Bytes()); del != nil {
		t.Errorf("deletes characters with %q in %q", del, moved.String())
	}
}
