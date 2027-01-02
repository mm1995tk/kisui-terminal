package state_test

import (
	"encoding/json"
	"fmt"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// ideCall runs a tool and returns the first text block; pending replies are
// returned through the channel.
func ideCallRaw(a *editor, tool string, args any) (chan ide.Reply, ide.Reply, bool) {
	b, _ := json.Marshal(args)
	ch := make(chan ide.Reply, 1)
	for _, e := range a.HandleEvent(event.IDECall{Tool: tool, Args: b, Reply: ch}) {
		if r, ok := e.(event.ReplyIDE); ok {
			r.To <- r.Reply
		}
	}
	select {
	case r := <-ch:
		return ch, r, true
	default:
		return ch, ide.Reply{Content: nil, Err: nil}, false
	}
}

func ideApp(t *testing.T) (*editor, string) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte("one\ntwo\nthree\n"), 0o644)
	return newCoreAt(dir, ""), f
}

func TestIDEOpenDiffAccept(t *testing.T) {
	a, f := ideApp(t)
	inside(a).Files.Open(f)
	args := map[string]any{"old_file_path": f, "new_file_path": f, "new_file_contents": "one\n2\nthree\n", "tab_name": "edit"}
	ch, _, done := ideCallRaw(a, "openDiff", args)
	if done || inside(a).Proposals.Len() != 1 {
		t.Fatalf("done=%v props=%d", done, inside(a).Proposals.Len())
	}
	if pressKeys(a, "enter"); inside(a).Proposals.Len() != 1 || len(ch) != 0 {
		t.Fatal("Enter answered")
	}
	pressKeys(a, "y")
	r := <-ch
	if len(r.Content) != 2 || r.Content[0].Text != "FILE_SAVED" || r.Content[1].Text != "one\n2\nthree\n" {
		t.Fatalf("reply = %+v", r)
	}
	if b, _ := os.ReadFile(f); string(b) != "one\ntwo\nthree\n" {
		t.Errorf("editor wrote the file; Claude Code does that: %q", b)
	}
	if inside(a).Proposals.Len() != 0 {
		t.Error("proposal remains")
	}
}

func TestIDEOpenDiffRejectAndNewFile(t *testing.T) {
	a, f := ideApp(t)
	args := map[string]any{"old_file_path": f, "new_file_path": f, "new_file_contents": "zzz\n", "tab_name": "edit"}
	ch, _, _ := ideCallRaw(a, "openDiff", args)
	a.Update(keys.Key{
		Code:        keys.KeyEscape,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	r := <-ch
	if r.Content[0].Text != "DIFF_REJECTED" || r.Content[1].Text != "edit" {
		t.Fatalf("reply = %+v", r)
	}
	if b, _ := os.ReadFile(f); string(b) != "one\ntwo\nthree\n" {
		t.Errorf("rejected diff wrote the file: %q", b)
	}
}

// A y/n question gets the keys before a proposal, so the proposal is not shown
// until the question is answered: a y meant for the proposal cannot answer it.
func TestIDEOpenDiffWaitsForQuestion(t *testing.T) {
	a, f := ideApp(t)
	inside(a).Ask.Open(ops.Question{Prompt: msg.S("close?"), Yes: msg.S("Close"), No: msg.S("Keep"), OnYes: nil, OnNo: func() []event.Effect { return nil }, Discards: false})
	ch, _, _ := ideCallRaw(a, "openDiff", map[string]any{"old_file_path": f, "new_file_path": f, "new_file_contents": "zzz\n", "tab_name": "edit"})
	shown := func() bool {
		return slices.ContainsFunc(a.Popups(testRoom(false)), func(p view.Popup) bool { return p.Name == view.PopupProposal })
	}
	if shown() {
		t.Error("the proposal is shown over the question")
	}
	pressKeys(a, "n")
	if !shown() || inside(a).Ask.Asking() {
		t.Fatalf("after the answer: shown %v, question %v", shown(), inside(a).Ask.Current())
	}
	pressKeys(a, "y")
	if r := <-ch; r.Content[0].Text != "FILE_SAVED" {
		t.Errorf("reply = %+v", r)
	}
}

// The status line says what was decided, the next proposal follows, and the
// tree is reloaded, with the marks of git, two watch ticks after an accepted one:
// the client writes the file by then.
func TestIDEDecisionsReachTheEditor(t *testing.T) {
	a, f := ideApp(t)
	made := filepath.Join(a.Facts().Root, "new.txt")
	args := func(path string) map[string]any {
		return map[string]any{"old_file_path": path, "new_file_path": path, "new_file_contents": "x\n", "tab_name": "edit"}
	}
	c1, _, _ := ideCallRaw(a, "openDiff", args("new.txt"))
	c2, _, _ := ideCallRaw(a, "openDiff", args(f))
	pressKeys(a, "y")
	if r := <-c1; r.Content[0].Text != "FILE_SAVED" || len(c2) != 0 {
		t.Fatalf("y: the first got %+v", r)
	}
	if !dicttest.Is(inside(a).Status.Msg(), dict.Dict.ProposalAccepted) || !strings.Contains(inside(a).Status.Msg().String(), "new.txt") || inside(a).Status.Bad() {
		t.Errorf("y: status %+v", inside(a).Status)
	}
	// The folder keeps its time, so that the tree finds the file only by the whole reload.
	before, err := os.Stat(a.Facts().Root)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(made, []byte("x\n"), 0o644)
	if err := os.Chtimes(a.Facts().Root, before.ModTime(), before.ModTime()); err != nil {
		t.Fatal(err)
	}
	inTree := func() bool {
		return slices.ContainsFunc(inside(a).Explorer.Flat(), func(n *explorer.Node) bool { return n.Path == made })
	}
	a.Update(event.WatchTick{})
	early := inTree()
	a.Update(event.WatchTick{})
	if early || !inTree() {
		t.Errorf("in the tree after one tick: %v, after two: %v", early, inTree())
	}
	pressKeys(a, "n")
	if r := <-c2; r.Content[0].Text != "DIFF_REJECTED" {
		t.Errorf("n: the second got %+v", r)
	}
	if !dicttest.Is(inside(a).Status.Msg(), dict.Dict.ProposalRejected) || !strings.Contains(inside(a).Status.Msg().String(), "a.txt") || inside(a).Status.Bad() {
		t.Errorf("n: status %+v", inside(a).Status)
	}
	if inside(a).Proposals.Len() > 0 {
		t.Error("a proposal is still open")
	}
}

// j and k scroll the proposal, which stays inside its lines when it is drawn.
func TestProposalKeysScroll(t *testing.T) {
	a, f := ideApp(t)
	resized(a, 100, 14)
	ideCallRaw(a, "openDiff", map[string]any{"old_file_path": f, "new_file_path": f, "tab_name": "edit",
		"new_file_contents": strings.Repeat("y\n", 30)})
	scroll := func(ks ...string) int {
		pressKeys(a, ks...)
		a.Fit(popupRoom())
		return inside(a).Proposals.First().Scroll
	}
	if got := scroll("k"); got != 0 {
		t.Errorf("above the top: %d", got)
	}
	if got := scroll("j", "j", "k"); got != 1 {
		t.Errorf("scroll = %d", got)
	}
	inside(a).Proposals.Scroll(99)
	if got, want := scroll("j"), len(inside(a).Proposals.First().Lines)-agentlink.ProposalRows(inside(a).Regions.Sizes().PopupH()); got != want {
		t.Errorf("at the end: %d, want %d", got, want)
	}
}

// A completion popup left open while the IDE connection's openFile moves the
// cursor goes at the next key, which goes on as usual: accepting it would
// replace from where it was opened to the new cursor.
func TestCompletionGoesWhenOpenFileMovesTheCursor(t *testing.T) {
	dir := t.TempDir()
	var src strings.Builder
	for i := 1; i <= 20; i++ {
		fmt.Fprintf(&src, "line %d\n", i)
	}
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(src.String()), 0o644)
	a := newCoreAt(dir, f)
	inside(a).Regions.SetFocus(regions.FocusEditor)
	tb := a.Facts().Cur.Text()
	tb.Buf.SetCursor(1, 4, false)
	inside(a).EditKeys.StartInsert()
	a.HandleEvent(event.LSPReply{Reply: language.Completion{
		Buf:   tb.Buf,
		Start: buffer.Pos{Row: 1, Col: 0},
		Items: []lspdata.CompletionItem{{
			Label:            "lineword",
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
	if _, r, _ := ideCallRaw(a, "openFile", map[string]any{"filePath": "a.txt", "startText": "line 15"}); r.Err != nil {
		t.Fatalf("openFile: %+v", r)
	}
	if listed(a) {
		t.Error("the popup of the old word is still drawn")
	}
	n := len(tb.Buf.Lines)
	a.Update(keys.Key{
		Code:        keys.KeyEnter,
		ShiftedCode: 0,
		BaseCode:    0,
		Text:        "",
		Mod:         0,
		Repeat:      false,
	})
	if len(tb.Buf.Lines) != n+1 || inside(a).LspUI.Completion() != nil {
		t.Errorf("lines %d -> %d (want a new line from Enter), comp=%v", n, len(tb.Buf.Lines), inside(a).LspUI.Completion())
	}
	if string(tb.Buf.Lines[1]) != "line 2" {
		t.Errorf("line 2 = %q", string(tb.Buf.Lines[1]))
	}
}
