package agentlink_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// answered is the one answer that tool gives at once.
func answered(t *testing.T, s *agentlink.State, d *desk.State, tool string, args map[string]string) ide.Reply {
	t.Helper()
	outs, _ := call(t, s, d, tool, args)
	rs := told(outs)
	if len(rs) != 1 {
		t.Fatalf("%s: answers %+v", tool, rs)
	}
	return rs[0]
}

// object is the JSON that tool answers with.
func object(t *testing.T, s *agentlink.State, d *desk.State, tool string, args map[string]string) map[string]any {
	t.Helper()
	r := answered(t, s, d, tool, args)
	if r.Err != nil {
		t.Fatalf("%s: %v", tool, r.Err)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(r.Content[0].Text), &m); err != nil {
		t.Fatalf("%s: %v in %q", tool, err, r.Content[0].Text)
	}
	return m
}

func TestOpenFileAndSelection(t *testing.T) {
	s, d, f, _ := linked(t)
	if m := object(t, s, d, "getCurrentSelection", nil); m["success"] != false {
		t.Errorf("no editor: %v", m)
	}
	r := answered(t, s, d, "openFile", map[string]string{"filePath": "a.txt", "startText": "in", "endText": "ne"})
	if r.Err != nil || !strings.Contains(r.Content[0].Text, f) {
		t.Fatalf("openFile: %+v", r)
	}
	m := object(t, s, d, "getCurrentSelection", nil)
	sel := m["selection"].(map[string]any)
	if m["text"] != "ine" || m["filePath"] != f || m["fileUrl"] != "file://"+f ||
		sel["isEmpty"] != false || sel["start"].(map[string]any)["character"] != float64(1) {
		t.Errorf("selection = %v", m)
	}
	ed := object(t, s, d, "getOpenEditors", nil)["tabs"].([]any)
	if len(ed) != 1 || ed[0].(map[string]any)["isActive"] != true || ed[0].(map[string]any)["label"] != "a.txt" {
		t.Errorf("editors = %v", ed)
	}
	if r := answered(t, s, d, "openFile", map[string]string{"filePath": "missing.txt"}); r.Err == nil {
		t.Error("missing file opened")
	}
	if r := answered(t, s, d, "bogus", nil); r.Err == nil {
		t.Error("bogus tool accepted")
	}
}

func TestCheckDocumentDirty(t *testing.T) {
	s, d, f, _ := linked(t)
	dirty := func() any { return object(t, s, d, "checkDocumentDirty", map[string]string{"filePath": f})["isDirty"] }
	if got := dirty(); got != nil {
		t.Errorf("not open: %v", got)
	}
	if _, ok := d.Open(f); !ok {
		t.Fatal("not opened")
	}
	if got := dirty(); got != false {
		t.Errorf("clean: %v", got)
	}
	d.CurText().Buf.Insert("X")
	if got := dirty(); got != true {
		t.Errorf("dirty: %v", got)
	}
}

// A client closes its proposals by name, also one that was decided already, or all at once.
// The person is told that they were decided, not that they rejected them.
func TestClosingProposals(t *testing.T) {
	s, d, fa, fb := linked(t)
	one, two, gone := proposed(t, s, d, fa, "one"), proposed(t, s, d, fb, "two"), proposed(t, s, d, fa, "gone")
	outs, _ := call(t, s, d, "close_tab", map[string]string{"tab_name": "one"})
	if r := told(outs); len(r) != 1 || r[0].Content[0].Text != "TAB_CLOSED" {
		t.Errorf("close_tab = %+v", r)
	}
	var said []string
	for _, o := range outs {
		if n, ok := o.(agentlink.Notice); ok {
			said = append(said, n.Msg.String())
		}
	}
	if len(said) != 1 || !dicttest.In(said[0], dict.Dict.ProposalDecided) || dicttest.In(said[0], dict.Dict.ProposalRejected) {
		t.Errorf("the person is told %q", said)
	}
	if r := <-one; r.Content[0].Text != "DIFF_REJECTED" {
		t.Errorf("the closed one got %+v", r)
	}
	if r := answered(t, s, d, "close_tab", map[string]string{"tab_name": "one"}); r.Content[0].Text != "TAB_CLOSED" {
		t.Errorf("close_tab after the decision = %+v", r)
	}
	s.Withdraw(gone)
	if r := answered(t, s, d, "closeAllDiffTabs", nil); r.Content[0].Text != "CLOSED_1_DIFF_TABS" {
		t.Errorf("closeAllDiffTabs = %+v", r)
	}
	if r := <-two; r.Content[0].Text != "DIFF_REJECTED" || r.Content[1].Text != "two" {
		t.Errorf("the one that was left got %+v", r)
	}
	if len(gone) != 0 || s.Proposals().Len() != 0 {
		t.Errorf("%d answers to the withdrawn call, %d proposals remain", len(gone), s.Proposals().Len())
	}
}

// A connected client is told of the selection when it moved, and is sent the place that the
// person gives it. Without one, the place is offered to paste.
func TestNotifications(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	s, d, f, _ := linked(t)
	srv, err := ide.Start(filepath.Dir(f), ide.Tools(), func(context.Context, string, json.RawMessage) ([]ide.Content, error) { return nil, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	s.Serve(srv)
	if _, ok := d.Open(f); !ok {
		t.Fatal("not opened")
	}
	if s.SendContext(d, noDiags{}); s.Agent().Context() == nil {
		t.Error("without a client the place is not offered to paste")
	}
	s.ContextKey(keys.Key{Code: keys.KeyEscape, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: 0, Repeat: false})
	c, _, err := websocket.DefaultDialer.Dial(fmt.Sprintf("ws://127.0.0.1:%d", srv.Port()), http.Header{ide.AuthHeader: {srv.Token()}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	read := func() map[string]any {
		t.Helper()
		var m map[string]any
		if err := c.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
		if err := c.ReadJSON(&m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	if err := c.WriteJSON(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}); err != nil {
		t.Fatal(err)
	}
	read()
	s.TellSelection(d)
	s.TellSelection(d) // unchanged: no second message
	d.CurText().Buf.SetCursor(1, 0, false)
	s.TellSelection(d)
	m1, m2 := read(), read()
	if m1["method"] != "selection_changed" || m2["params"].(map[string]any)["selection"].(map[string]any)["start"].(map[string]any)["line"] != float64(1) {
		t.Errorf("notifications = %v %v", m1, m2)
	}
	if s.SendContext(d, noDiags{}); s.Agent().Context() != nil {
		t.Fatal("not mentioned")
	}
	if m := read(); m["method"] != "at_mentioned" || m["params"].(map[string]any)["lineStart"] != float64(1) {
		t.Errorf("at_mentioned = %v", m)
	}
}
