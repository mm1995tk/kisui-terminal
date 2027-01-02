package state_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// bubbleIn reports whether tb shows the bubble of the pointing, and under which lines.
func bubbleIn(a *editor, tb *desk.Tab) (start, end int, ok bool) {
	return inside(a).Agent.Point().BubbleIn(tb.Path(), len(tb.Buf.Lines))
}

// pointCall sends "point" and returns the reply with the Effects of the request.
func pointCall(a *editor, path, lines, text string) (ctl.Response, []event.Effect) {
	ch := make(chan agentlink.Answer, 1)
	effs := a.Update(event.CtlCall{Req: ctl.Request{
		Cmd:   "point",
		Path:  path,
		Line:  lines,
		Text:  text,
		Op:    "",
		Stops: nil,
	}, Reply: ch})
	for _, e := range effs {
		if rc, ok := e.(event.ReplyCtl); ok {
			rc.To <- rc.Resp
		}
	}
	return (<-ch).Wire(), effs
}

func fadeTimer(effs []event.Effect) (event.AgentReply, bool) {
	for _, e := range effs {
		if st, ok := e.(event.StartTimer); ok {
			if r, ok := st.Fire.(event.AgentReply); ok {
				_, fades := r.Reply.(agentlink.Faded)
				return r, fades && st.After == 3*time.Second
			}
		}
	}
	return event.AgentReply{Reply: nil}, false
}

func numbered(n int) string {
	var sb strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&sb, "line %d\n", i)
	}
	return sb.String()
}

func TestPointOpensTheFileAndLightsTheLines(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(100)), 0o644)
	g := filepath.Join(dir, "b.txt")
	os.WriteFile(g, []byte("b\n"), 0o644)
	a, _ := newTestCore(t, dir, g, 100, 30)
	resized(a, 100, 30)
	inside(a).Regions.SetFocus(regions.FocusTerminal)
	if inside(a).Regions.Sizes().EditRows < 10 {
		t.Fatalf("edit rows = %d", inside(a).Regions.Sizes().EditRows)
	}

	r, effs := pointCall(a, f, "50-52", "the words")
	if !r.OK {
		t.Fatalf("point: %+v", r)
	}
	tb := a.Facts().Cur.Text()
	if tb == nil || tb.Buf.Path != f || tb.Buf.Cur.Row != 49 || tb.Buf.Cur.Col != 0 {
		t.Fatalf("cur = %v", tb)
	}
	if a.Facts().Focus != regions.FocusTerminal {
		t.Errorf("the keys moved to %v", a.Facts().Focus)
	}
	if s := tb.Buf.ScrollRow; s > 49 || 51+4 >= s+inside(a).Regions.Sizes().EditRows {
		t.Errorf("scroll %d does not show lines 50-52 and the bubble in %d rows", s, inside(a).Regions.Sizes().EditRows)
	}
	p := textPane(a, tb, 80, inside(a).Regions.Sizes().EditRows)
	var lit []int
	for _, l := range p.Lines {
		if l.Point {
			lit = append(lit, l.No)
		}
	}
	if fmt.Sprint(lit) != "[49 50 51]" {
		t.Errorf("lit lines = %v", lit)
	}
	if s, e, ok := bubbleIn(a, tb); !ok || s != 49 || e != 51 {
		t.Errorf("bubble = %d %d %v", s, e, ok)
	}
	bubble := popupNamed(t, a, view.PopupPoint)
	if lines := popupText(t, bubble).Lines; !strings.Contains(bubble.Title, dict.Current().PointTitle()) || bubble.Hint != " Esc close " || len(lines) != 1 || spansText(lines[0].Spans) != "the words" {
		t.Errorf("bubble = %+v", bubble)
	}
	if at := bubble.At; at != (view.AtText{ID: f, Row: 49, Rows: 3, Col: 0, Above: false}) {
		t.Errorf("the bubble hangs from %+v, not from lines 50-52", at)
	}

	// The light fades after pointFade; the bubble stays.
	fade, ok := fadeTimer(effs)
	if !ok {
		t.Fatalf("no fade timer in %v", effs)
	}
	a.Update(fade)
	if _, _, ok := inside(a).Agent.Point().LitIn(tb.Path()); ok {
		t.Error("still lit after the fade")
	}
	if _, _, ok := bubbleIn(a, tb); !ok {
		t.Error("the bubble went with the light")
	}

	// A key for the terminal leaves the bubble; Esc in the editor only closes it.
	a.HandleKey(keys.Key{
		Code:        'x',
		Text:        "x",
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	})
	if inside(a).Agent.Point().Cur() == nil {
		t.Fatal("a key for the terminal closed the bubble")
	}
	inside(a).Regions.SetFocus(regions.FocusEditor)
	inside(a).EditKeys.StartInsert()
	a.HandleKey(keys.Key{
		Code:        keys.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if inside(a).Agent.Point().Cur() != nil || inside(a).EditKeys.Mode() != editkeys.Insert {
		t.Errorf("Esc: point=%v mode=%v", inside(a).Agent.Point().Cur(), inside(a).EditKeys.Mode())
	}
}

func TestPointKeyClosesTheBubbleAndGoesOn(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(10)), 0o644)
	a, _ := newTestCore(t, dir, f, 100, 30)
	resized(a, 100, 30)
	inside(a).Regions.SetFocus(regions.FocusEditor)
	if r, _ := pointCall(a, f, "3", "x"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	a.HandleKey(keys.Key{
		Code:        'j',
		Text:        "j",
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	})
	if inside(a).Agent.Point().Cur() == nil || inside(a).Agent.Point().Cur().Bubble || a.Facts().Cur.Text().Buf.Cur.Row != 3 {
		t.Errorf("j: point=%+v row=%d", inside(a).Agent.Point().Cur(), a.Facts().Cur.Text().Buf.Cur.Row)
	}
	// Without text there is no bubble, and the light alone goes with the fade.
	_, effs := pointCall(a, f, "5", "")
	if _, _, ok := bubbleIn(a, a.Facts().Cur.Text()); ok {
		t.Error("a bubble without text")
	}
	fade, _ := fadeTimer(effs)
	// The fade of an older pointing does not end a newer one.
	pointCall(a, f, "6", "")
	a.Update(fade)
	if _, _, ok := inside(a).Agent.Point().LitIn(a.Facts().Cur.Text().Path()); !ok {
		t.Error("an old fade put out the new light")
	}
}

func TestPointAtTheChangedSideOfADiff(t *testing.T) {
	a, file := gitDiffApp(t)
	other := filepath.Join(a.Facts().Root, "new.txt")
	inside(a).Files.Open(other)
	*gitdiff.PartsForTest(inside(a).Desk.Diff()).Left = true
	// a.txt is "a c d x e" against "a b c d e": line 4 (x) is added.
	if r, _ := pointCall(a, file, "4", "added"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	tb := a.Facts().Cur.Text()
	if tb.Buf.Path != file || inside(a).Desk.Diff().Left() || a.DiffSides().DiffFor(tb) == nil {
		t.Fatalf("not the diff of a.txt: path=%s left=%v", tb.Buf.Path, inside(a).Desk.Diff().Left())
	}
	g := frame.DiffGeom{
		Top:    1,
		H:      20,
		RightW: 40,
		LeftW:  0,
		RightX: 0,
		BarX:   0,
	}
	panes := diffPanes(a, tb, a.DiffSides().DiffFor(tb), g)
	var lit []string
	for _, p := range panes {
		for _, l := range p.Lines {
			if l.Point {
				lit = append(lit, fmt.Sprintf("%s:%d", p.Diff.Side, l.No))
			}
		}
	}
	if strings.Join(lit, ",") != "new:3" {
		t.Errorf("lit = %v", lit)
	}
}

func TestPointDropsTheCompletionOfTheOldCursor(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(20)), 0o644)
	a, _ := newTestCore(t, dir, f, 100, 30)
	resized(a, 100, 30)
	tb := a.Facts().Cur.Text()
	inside(a).EditKeys.StartInsert()
	a.HandleEvent(event.LSPReply{Reply: language.Completion{
		Buf:   tb.Buf,
		Start: buffer.Pos{Row: 0, Col: 0},
		Items: []lspdata.CompletionItem{{
			Label:            "line",
			Detail:           "",
			Kind:             0,
			InsertText:       "",
			FilterText:       "",
			SortText:         "",
			TextEdit:         nil,
			InsertTextFormat: 0,
		}},
	}})
	if !listed(a) {
		t.Fatal("no completion popup")
	}
	if r, _ := pointCall(a, f, "15", "x"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	if inside(a).LspUI.Completion() != nil {
		t.Error("the completion of the old cursor is still open")
	}
}

func TestPointCountsTheLinesOfTheHeadSide(t *testing.T) {
	a, file := sidesApp(t)
	pressKeys(a, "space", "g", "x") // the right side is HEAD
	loadSides(a)
	if !inside(a).Desk.Diff().HeadShown() {
		t.Fatal("HEAD is not shown on the right")
	}
	a.Closing().Close(true)
	// The working tree is shorter than HEAD (20 lines): the lines of HEAD count.
	os.WriteFile(file, []byte("a\nb\n"), 0o644)
	if r, _ := pointCall(a, file, "15", "x"); !r.OK {
		t.Fatalf("point at a line of HEAD: %+v", r)
	}
	if a.Facts().Cur.Tab.Buf.Cur.Row != 14 || !a.Facts().Cur.Tab.Buf.ReadOnly {
		t.Errorf("cursor row = %d, HEAD view = %v", a.Facts().Cur.Tab.Buf.Cur.Row, a.Facts().Cur.Tab.Buf.ReadOnly)
	}
	// HEAD ends with a newline: 20 lines and the empty 21st.
	if r, _ := pointCall(a, file, "22", "x"); r.OK {
		t.Error("a line past HEAD's end was taken")
	}
	if a.Facts().Cur.Tab.Buf.Cur.Row != 14 {
		t.Errorf("cursor row = %d", a.Facts().Cur.Tab.Buf.Cur.Row)
	}
}

func TestPointDropsACompletionReplyForTheOldCursor(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(20)), 0o644)
	a, _ := newTestCore(t, dir, f, 100, 30)
	resized(a, 100, 30)
	tb := a.Facts().Cur.Text()
	tb.Buf.SetCursor(1, 4, false)
	inside(a).EditKeys.StartInsert()
	old := buffer.Pos{Row: 1, Col: 0} // a request sent before the pointing
	if r, _ := pointCall(a, f, "15", "x"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	a.Update(event.LSPReply{Reply: language.Completion{
		Buf:   tb.Buf,
		Start: old,
		Items: []lspdata.CompletionItem{{
			Label:            "line",
			Detail:           "",
			Kind:             0,
			InsertText:       "",
			FilterText:       "",
			SortText:         "",
			TextEdit:         nil,
			InsertTextFormat: 0,
		}},
	}})
	if inside(a).LspUI.Completion() != nil {
		t.Error("a reply for the old cursor opened the completion")
	}
}

func TestPointPutsTheCursorAsSetCursorDoes(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(20)), 0o644)
	a, _ := newTestCore(t, dir, f, 100, 30)
	resized(a, 100, 30)
	inside(a).Regions.SetFocus(regions.FocusEditor)
	b := a.Facts().Cur.Text().Buf
	b.SetCursor(0, 5, false) // j/k keep column 5
	if r, _ := pointCall(a, f, "10", ""); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	a.HandleKey(keys.Key{
		Code:        'j',
		Text:        "j",
		ShiftedCode: 0,
		BaseCode:    0,
		Mod:         0,
		Repeat:      false,
	})
	if b.Cur.Row != 10 || b.Cur.Col != 0 {
		t.Errorf("after j: %+v, want row 10 col 0", b.Cur)
	}
}

func TestPointDropsAPendingMouseHover(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(20)), 0o644)
	a, _ := newTestCore(t, dir, f, 100, 30)
	resized(a, 100, 30)
	inside(a).Regions.SetFocus(regions.FocusEditor)
	mouseHover := lspui.MouseHover{Buf: a.Facts().Cur.Text().Buf, Seq: *lspui.HoverPartsForTest(inside(a).LspUI).Seq}
	pending := &mouseHover // asked before the pointing
	if r, _ := pointCall(a, f, "15", "x"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	a.Update(event.LSPReply{Reply: language.Hover{Text: "old docs", Mouse: pending, Cursor: lspui.AtCursor(nil)}})
	if a.Facts().HoverOpen {
		t.Error("the hover asked for before the pointing came over it")
	}
}
