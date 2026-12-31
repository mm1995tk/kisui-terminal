package state

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// ideCall runs a tool and returns the first text block; pending replies are
// returned through the channel.
func ideCallRaw(a *State, tool string, args any) (chan ide.Reply, ide.Reply, bool) {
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

func ideJSON(t *testing.T, a *State, tool string, args any) map[string]any {
	t.Helper()
	_, r, done := ideCallRaw(a, tool, args)
	if !done || r.Err != nil {
		t.Fatalf("%s: done=%v err=%v", tool, done, r.Err)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(r.Content[0].Text), &m); err != nil {
		t.Fatalf("%s: %v in %q", tool, err, r.Content[0].Text)
	}
	return m
}

func ideApp(t *testing.T) (*State, string) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte("one\ntwo\nthree\n"), 0o644)
	return newCoreAt(dir, ""), f
}

func TestIDEOpenFileAndSelection(t *testing.T) {
	a, f := ideApp(t)
	if m := ideJSON(t, a, "getCurrentSelection", nil); m["success"] != false {
		t.Errorf("no editor: %v", m)
	}
	_, r, _ := ideCallRaw(a, "openFile", map[string]any{"filePath": "a.txt", "startText": "tw", "endText": "wo"})
	if r.Err != nil || !strings.Contains(r.Content[0].Text, f) {
		t.Fatalf("openFile: %+v", r)
	}
	m := ideJSON(t, a, "getCurrentSelection", nil)
	sel := m["selection"].(map[string]any)
	if m["text"] != "two" || m["filePath"] != f || m["fileUrl"] != "file://"+f ||
		sel["isEmpty"] != false || sel["start"].(map[string]any)["line"] != float64(1) {
		t.Errorf("selection = %v", m)
	}
	ed := ideJSON(t, a, "getOpenEditors", nil)["tabs"].([]any)
	if len(ed) != 1 || ed[0].(map[string]any)["isActive"] != true || ed[0].(map[string]any)["label"] != "a.txt" {
		t.Errorf("editors = %v", ed)
	}
	if _, r, _ := ideCallRaw(a, "openFile", map[string]any{"filePath": "missing.txt"}); r.Err == nil {
		t.Error("missing file opened")
	}
	if _, r, _ := ideCallRaw(a, "bogus", nil); r.Err == nil {
		t.Error("bogus tool accepted")
	}
}

func TestIDEDirtyAndSave(t *testing.T) {
	a, f := ideApp(t)
	a.files().Open(f)
	if m := ideJSON(t, a, "checkDocumentDirty", map[string]any{"filePath": f}); m["isDirty"] != false {
		t.Errorf("clean: %v", m)
	}
	a.desk.CurText().Buf.Insert("X")
	if m := ideJSON(t, a, "checkDocumentDirty", map[string]any{"filePath": f}); m["isDirty"] != true {
		t.Errorf("dirty: %v", m)
	}
	ideJSON(t, a, "saveDocument", map[string]any{"filePath": f})
	if b, _ := os.ReadFile(f); !strings.HasPrefix(string(b), "X") {
		t.Errorf("not saved: %q", b)
	}
}

func TestIDEOpenDiffAccept(t *testing.T) {
	a, f := ideApp(t)
	a.files().Open(f)
	args := map[string]any{"old_file_path": f, "new_file_path": f, "new_file_contents": "one\n2\nthree\n", "tab_name": "edit"}
	ch, _, done := ideCallRaw(a, "openDiff", args)
	if done || a.link.Proposals().Len() != 1 {
		t.Fatalf("done=%v props=%d", done, a.link.Proposals().Len())
	}
	if pressKeys(a, "enter"); a.link.Proposals().Len() != 1 || len(ch) != 0 {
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
	if a.link.Proposals().Len() != 0 {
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
	a.ask.Open(ops.Question{Prompt: msg.S("close?"), Yes: msg.S("Close"), No: msg.S("Keep"), OnYes: nil, OnNo: func() []event.Effect { return nil }, Discards: false})
	ch, _, _ := ideCallRaw(a, "openDiff", map[string]any{"old_file_path": f, "new_file_path": f, "new_file_contents": "zzz\n", "tab_name": "edit"})
	shown := func() bool {
		return slices.ContainsFunc(a.Popups(testRoom(false)), func(p view.Popup) bool { return p.Name == view.PopupProposal })
	}
	if shown() {
		t.Error("the proposal is shown over the question")
	}
	pressKeys(a, "n")
	if !shown() || a.ask.Asking() {
		t.Fatalf("after the answer: shown %v, question %v", shown(), a.ask.Current())
	}
	pressKeys(a, "y")
	if r := <-ch; r.Content[0].Text != "FILE_SAVED" {
		t.Errorf("reply = %+v", r)
	}
}

func TestIDECloseAndCancel(t *testing.T) {
	a, f := ideApp(t)
	args := func(n string) map[string]any {
		return map[string]any{"old_file_path": f, "new_file_path": f, "new_file_contents": "x\n", "tab_name": n}
	}
	c1, _, _ := ideCallRaw(a, "openDiff", args("one"))
	c2, _, _ := ideCallRaw(a, "openDiff", args("two"))
	c3, _, _ := ideCallRaw(a, "openDiff", args("three"))
	if _, r, _ := ideCallRaw(a, "close_tab", map[string]any{"tab_name": "one"}); r.Content[0].Text != "TAB_CLOSED" {
		t.Errorf("close_tab = %+v", r)
	}
	if _, r, _ := ideCallRaw(a, "close_tab", map[string]any{"tab_name": "one"}); r.Content[0].Text != "TAB_CLOSED" {
		t.Errorf("close_tab after decision = %+v", r)
	}
	if r := <-c1; r.Content[0].Text != "DIFF_REJECTED" {
		t.Errorf("closed tab reply = %+v", r)
	}
	if dicttest.In(a.status.Msg().String(), dict.Dict.ProposalRejected) || !dicttest.In(a.status.Msg().String(), dict.Dict.ProposalDecided) {
		t.Errorf("close_tab status = %q", a.status.Msg())
	}
	a.link.Withdraw(c3)
	if a.link.Proposals().Len() != 1 {
		t.Errorf("props after cancel = %d", a.link.Proposals().Len())
	}
	if _, r, _ := ideCallRaw(a, "closeAllDiffTabs", nil); r.Content[0].Text != "CLOSED_1_DIFF_TABS" {
		t.Errorf("closeAll = %+v", r)
	}
	if r := <-c2; r.Content[0].Text != "DIFF_REJECTED" || r.Content[1].Text != "two" {
		t.Errorf("the one that was left got %+v", r)
	}
	if len(c3) != 0 {
		t.Errorf("the cancelled call was answered: %+v", <-c3)
	}
	if a.link.Proposals().Len() != 0 {
		t.Error("proposals remain")
	}
}

// The status line says what was decided, the next proposal follows, and the
// tree shows the file the client writes after an accepted one two watch ticks
// later.
func TestIDEDecisionsReachTheEditor(t *testing.T) {
	a, f := ideApp(t)
	made := filepath.Join(a.root, "new.txt")
	args := func(path string) map[string]any {
		return map[string]any{"old_file_path": path, "new_file_path": path, "new_file_contents": "x\n", "tab_name": "edit"}
	}
	c1, _, _ := ideCallRaw(a, "openDiff", args("new.txt"))
	c2, _, _ := ideCallRaw(a, "openDiff", args(f))
	pressKeys(a, "y")
	if r := <-c1; r.Content[0].Text != "FILE_SAVED" || len(c2) != 0 {
		t.Fatalf("y: the first got %+v", r)
	}
	if !dicttest.Is(a.status.Msg(), dict.Dict.ProposalAccepted) || !strings.Contains(a.status.Msg().String(), "new.txt") || a.status.Bad() {
		t.Errorf("y: status %+v", a.status)
	}
	os.WriteFile(made, []byte("x\n"), 0o644)
	inTree := func() bool {
		return slices.ContainsFunc(a.explorer.Flat(), func(n *explorer.Node) bool { return n.Path == made })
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
	if !dicttest.Is(a.status.Msg(), dict.Dict.ProposalRejected) || !strings.Contains(a.status.Msg().String(), "a.txt") || a.status.Bad() {
		t.Errorf("n: status %+v", a.status)
	}
	if a.link.Proposals().Len() > 0 {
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
		a.link.Fit(a.regions.Sizes().PopupH())
		return a.link.Proposals().First().Scroll
	}
	if got := scroll("k"); got != 0 {
		t.Errorf("above the top: %d", got)
	}
	if got := scroll("j", "j", "k"); got != 1 {
		t.Errorf("scroll = %d", got)
	}
	a.link.Proposals().Scroll(99)
	if got, want := scroll("j"), len(a.link.Proposals().First().Lines)-agentlink.ProposalRows(a.regions.Sizes().PopupH()); got != want {
		t.Errorf("at the end: %d, want %d", got, want)
	}
}

func TestIDENotifications(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	a, f := ideApp(t)
	srv, err := ide.Start(a.root, ide.Tools(), func(context.Context, string, json.RawMessage) ([]ide.Content, error) { return nil, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	a.link.Serve(srv)
	a.files().Open(f)
	if a.Agents().SendContext(); a.link.Agent().Context() == nil {
		t.Error("without a client the place is offered to paste")
	}
	pressKeys(a, "esc")
	c, _, err := websocket.DefaultDialer.Dial(fmt.Sprintf("ws://127.0.0.1:%d", srv.Port()), http.Header{ide.AuthHeader: {srv.Token()}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.WriteJSON(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"})
	c.ReadJSON(&map[string]any{})
	read := func() map[string]any {
		var m map[string]any
		c.SetReadDeadline(time.Now().Add(3 * time.Second))
		if err := c.ReadJSON(&m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	a.link.TellSelection(&a.desk)
	a.link.TellSelection(&a.desk) // unchanged: no second message
	a.desk.CurText().Buf.GotoLine(2)
	a.link.TellSelection(&a.desk)
	m1, m2 := read(), read()
	if m1["method"] != "selection_changed" || m2["params"].(map[string]any)["selection"].(map[string]any)["start"].(map[string]any)["line"] != float64(1) {
		t.Errorf("notifications = %v %v", m1, m2)
	}
	if a.Agents().SendContext(); a.link.Agent().Context() != nil {
		t.Fatal("not mentioned")
	}
	if m := read(); m["method"] != "at_mentioned" || m["params"].(map[string]any)["lineStart"] != float64(1) {
		t.Errorf("at_mentioned = %v", m)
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
	a.regions.SetFocus(regions.FocusEditor)
	tb := a.desk.CurText()
	tb.Buf.SetCursor(1, 4, false)
	a.editKeys.StartInsert()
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
	if !a.lang.Completing(&a.desk) {
		t.Fatal("no completion popup")
	}
	if _, r, _ := ideCallRaw(a, "openFile", map[string]any{"filePath": "a.txt", "startText": "line 15"}); r.Err != nil {
		t.Fatalf("openFile: %+v", r)
	}
	if a.lang.Completing(&a.desk) {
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
	if len(tb.Buf.Lines) != n+1 || a.lang.Popups().Completion() != nil {
		t.Errorf("lines %d -> %d (want a new line from Enter), comp=%v", n, len(tb.Buf.Lines), a.lang.Popups().Completion())
	}
	if string(tb.Buf.Lines[1]) != "line 2" {
		t.Errorf("line 2 = %q", string(tb.Buf.Lines[1]))
	}
}
