package state_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp/lsptest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/state"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// fillIn puts the snippet text at the cursor, as a press on a candidate with it does.
func fillIn(a *editor, text string) {
	b := a.Facts().Cur.Text().Buf
	a.HandleEvent(event.LSPReply{Reply: language.Completion{Buf: b, Start: b.Cur, Items: []lspdata.CompletionItem{{
		Label: "snippet", Detail: "", Kind: 0, InsertText: text, FilterText: "", SortText: "", TextEdit: nil, InsertTextFormat: 2,
	}}}})
	a.PressItem(view.PopupCompletion, 0, 0)
}

// answered is a core with text in insert mode, the cursor at its end, and the
// completion list of its last word open with one candidate.
func answered(t *testing.T, text, insert string, format int) *editor {
	t.Helper()
	a := newCoreWithText(t, "")
	inside(a).Regions.SetFocus(regions.FocusEditor)
	inside(a).EditKeys.StartInsert()
	b := a.Facts().Cur.Text().Buf
	b.Insert(text)
	a.HandleEvent(event.LSPReply{Reply: language.Completion{Buf: b, Start: lspui.WordStart(b), Items: []lspdata.CompletionItem{{
		Label:            insert,
		Detail:           "",
		Kind:             0,
		InsertText:       insert,
		FilterText:       "",
		SortText:         "",
		TextEdit:         nil,
		InsertTextFormat: format,
	}}}})
	if !listed(a) {
		t.Fatal("no completion list")
	}
	return a
}

func TestAcceptedCompletionGoesIntoTheFile(t *testing.T) {
	a := answered(t, "x = fo", "foo", 0)
	pressKeys(a, "enter")
	if got := a.Facts().Cur.Text().Buf.Text(); got != "x = foo" || inside(a).LspUI.Completion() != nil || !inside(a).Desk.Follows() {
		t.Errorf("text = %q, list %+v, follow %v", got, inside(a).LspUI.Completion(), inside(a).Desk.Follows())
	}

	a = answered(t, "fo", "foo(${1:a})", 2)
	pressKeys(a, "enter")
	if b := a.Facts().Cur.Text().Buf; b.Text() != "foo(a)" || b.SelectedText() != "a" {
		t.Errorf("snippet: text = %q, its stop has %q", b.Text(), b.SelectedText())
	}
}

// The list and the popup of the signature go with what is typed and erased.
func TestPopupsFollowTheKeys(t *testing.T) {
	a := answered(t, "x = f", "foo", 0)
	erase := func() {
		a.Update(keys.Key{Code: keys.KeyBackspace, ShiftedCode: 0, BaseCode: 0, Text: "", Mod: 0, Repeat: false})
	}
	pressKeys(a, "o")
	erase()
	if !listed(a) {
		t.Error("the list closed inside its word")
	}
	erase()
	erase()
	if inside(a).LspUI.Completion() != nil {
		t.Error("the list stays after its word was erased")
	}

	help := lspdata.SignatureHelp{Label: "f()", ParamStart: 0, ParamEnd: 0}
	pressKeys(a, "f", "(")
	a.HandleEvent(event.LSPReply{Reply: language.Signature{Asked: inside(a).LspUI.Sig().Ask(a.Facts().Cur.Text().Buf, false), Help: &help}})
	if !slices.Contains(popupNames(a), view.PopupSignature) {
		t.Fatal("no signature")
	}
	if pressKeys(a, ")"); slices.Contains(popupNames(a), view.PopupSignature) {
		t.Error("the signature stays after the call was closed")
	}
}

func TestRepliesWithNothingToShowAreSaid(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.HandleEvent(event.LSPReply{Reply: language.Hover{Text: "", Mouse: nil, Cursor: lspui.AtCursor(a.Facts().Cur.Text().Buf)}})
	if !dicttest.Is(inside(a).Status.Msg(), dict.Dict.NoHover) || inside(a).Status.Bad() {
		t.Errorf("hover: %+v", inside(a).Status)
	}
	a.HandleEvent(event.LSPReply{Reply: language.Signature{Asked: inside(a).LspUI.Sig().Ask(a.Facts().Cur.Text().Buf, true), Help: nil}})
	if !dicttest.Is(inside(a).Status.Msg(), dict.Dict.SignatureNone) || inside(a).Status.Bad() {
		t.Errorf("signature: %+v", inside(a).Status)
	}
}

func TestPointerOnAWordWaitsBeforeItsHover(t *testing.T) {
	a := newCoreWithText(t, "word\n")
	effs := a.TextPointer().RestOnText(false, 0, 1)
	if len(effs) != 1 {
		t.Fatalf("effects = %#v", effs)
	}
	timer, ok := effs[0].(event.StartTimer)
	if !ok {
		t.Fatalf("effects = %#v", effs)
	}
	if d, ok := timer.Fire.(event.HoverDwell); !ok || d.Seq != *lspui.HoverPartsForTest(inside(a).LspUI).Seq {
		t.Errorf("the timer fires %#v", timer.Fire)
	}
}

// withServer is a core on a.go, which holds src, whose language server has
// every capability and answers with answer.
func withServer(t *testing.T, src string, answer lsptest.Answer) *editor {
	t.Helper()
	dir := t.TempDir()
	f := filepath.Join(dir, "a.go")
	if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newCoreAt(dir, "")
	inside(a).Cfg.Servers["gopls"] = lsptest.Command(t, "gopls", map[string]any{
		"completionProvider":      map[string]any{},
		"definitionProvider":      true,
		"codeActionProvider":      map[string]any{"resolveProvider": true},
		"workspaceSymbolProvider": true,
	}, answer)
	t.Cleanup(a.Close)
	resized(a, 100, 30)
	if !inside(a).Files.Open(f) {
		t.Fatal("a.go did not open")
	}
	inside(a).Regions.SetFocus(regions.FocusEditor)
	ready(t, a)
	return a
}

// ready waits until the servers of the file shown have started, which the status line tells.
func ready(t *testing.T, a *editor) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(time.Millisecond) {
		said := a.StatusOf().Language.String()
		if strings.Contains(said, "[") && !strings.Contains(said, "…") {
			return
		}
		if time.Now().After(end) {
			t.Fatalf("no server started: the status line says %q", said)
		}
	}
}

// request makes the request that effs asks for and hands the core its reply.
func request(t *testing.T, a *editor, effs []event.Effect) []event.Effect {
	t.Helper()
	if len(effs) != 1 {
		t.Fatalf("effects = %#v (%s)", effs, inside(a).Status.Msg())
	}
	r, ok := effs[0].(event.RunLSP)
	if !ok {
		t.Fatalf("effects = %#v", effs)
	}
	ctx, cancel := context.WithTimeout(t.Context(), event.LspTimeout)
	defer cancel()
	ev := r.Run(ctx)
	if ev == nil {
		return nil
	}
	return a.HandleEvent(ev)
}

// place is a location in the file shown, as a server writes it.
func place(a *editor, row int) map[string]any {
	at := lspdata.Position{Line: row, Character: 0}
	return map[string]any{"uri": lspdata.URI(a.Facts().Cur.Text().Buf.Path), "range": lspdata.Range{Start: at, End: at}}
}

// definition asks where what the cursor is on is defined (gd).
func definition(a *editor) []event.Effect {
	pressKeys(a, "g")
	return a.HandleKey(textKey("d"))
}

func TestDefinitionIsGoneTo(t *testing.T) {
	var a *editor
	var found []any
	a = withServer(t, "package a\n\nvar x int\nvar y int\n", func(string, json.RawMessage) any { return found })
	request(t, a, definition(a))
	if inside(a).Status.Msg().String() != dict.Current().LSPNotFound(msg.T(dict.Dict.LSPDefinition)) || !inside(a).Status.Bad() {
		t.Errorf("none: %+v", inside(a).Status)
	}
	found = []any{place(a, 2)}
	request(t, a, definition(a))
	if got := a.Facts().Cur.Text().Buf.Cur.Row; got != 2 || inside(a).Pal.Open() {
		t.Errorf("one: row %d, list %v", got, inside(a).Pal.Open())
	}
	a.Facts().Cur.Text().Buf.Cur.Row = 0
	found = []any{place(a, 2), place(a, 3)}
	request(t, a, definition(a))
	if !inside(a).Pal.Open() || len(inside(a).Pal.Rows()) != 2 || inside(a).Pal.Rows()[1].Label.String() != "a.go:4" || inside(a).Pal.Rows()[1].Detail.String() != "var y int" {
		t.Fatalf("two: %+v", inside(a).Pal.Rows())
	}
	inside(a).Pal.Picked(1)
	if got := a.Facts().Cur.Text().Buf.Cur.Row; got != 3 {
		t.Errorf("picked: row %d", got)
	}
}

// The action that is picked goes back to its server for its edit, the edit is
// made, and the server runs its command.
func TestCodeActionIsResolvedAndRun(t *testing.T) {
	ran := make(chan string, 1)
	var a *editor
	a = withServer(t, "package a\n", func(method string, params json.RawMessage) any {
		switch method {
		case "textDocument/codeAction":
			return []any{
				map[string]any{"title": "extract", "kind": "refactor"},
				map[string]any{"title": "fix", "kind": "quickfix"},
			}
		case "codeAction/resolve":
			var act map[string]any
			json.Unmarshal(params, &act)
			start := lspdata.Position{Line: 0, Character: 8}
			end := lspdata.Position{Line: 0, Character: 9}
			act["edit"] = map[string]any{"changes": map[string]any{
				lspdata.URI(a.Facts().Cur.Text().Buf.Path): []lspdata.TextEdit{{Range: lspdata.Range{Start: start, End: end}, NewText: "b"}},
			}}
			act["command"] = map[string]any{"title": "", "command": "after " + act["title"].(string)}
			return act
		case "workspace/executeCommand":
			var cmd lspdata.Command
			json.Unmarshal(params, &cmd)
			ran <- cmd.Command
		}
		return nil
	})
	request(t, a, state.SpaceMode(a.State, "l", "."))
	if len(inside(a).Pal.Rows()) != 2 || inside(a).Pal.Rows()[0].Label.String() != "fix" {
		t.Fatalf("list: %+v", inside(a).Pal.Rows())
	}
	effs := request(t, a, inside(a).Pal.Picked(0))
	if got := a.Facts().Cur.Text().Buf.Text(); got != "package b\n" {
		t.Errorf("text = %q", got)
	}
	request(t, a, effs)
	select {
	case got := <-ran:
		if got != "after fix" {
			t.Errorf("ran %q", got)
		}
	default:
		t.Error("the command did not run")
	}
}

func TestProjectSymbolsAreAskedForAsTheInputChanges(t *testing.T) {
	var a *editor
	a = withServer(t, "package a\n\nfunc run() {}\n", func(_ string, params json.RawMessage) any {
		var p struct{ Query string }
		json.Unmarshal(params, &p)
		return []any{map[string]any{"name": p.Query + "un", "kind": 12, "location": place(a, 2)}}
	})
	state.SpaceMode(a.State, "l", "S")
	effs := a.HandlePaste(keys.Paste{Content: "r"})
	if len(effs) != 1 {
		t.Fatalf("effects = %#v", effs)
	}
	timer, ok := effs[0].(event.StartTimer)
	if !ok {
		t.Fatalf("effects = %#v", effs)
	}
	request(t, a, a.HandleEvent(timer.Fire))
	if len(inside(a).Pal.Rows()) != 1 || inside(a).Pal.Rows()[0].Label.String() != "run" || inside(a).Pal.Rows()[0].Detail.String() != dict.Current().SymbolFunction()+"  a.go:3" {
		t.Fatalf("list: %+v", inside(a).Pal.Rows())
	}
	inside(a).Pal.Close()
	if effs := a.HandleEvent(timer.Fire); effs != nil {
		t.Errorf("the closed list asks: %#v", effs)
	}
	inside(a).Pal.Picked(0)
	if got := a.Facts().Cur.Text().Buf.Cur.Row; got != 2 {
		t.Errorf("picked: row %d", got)
	}
}

func TestDiagnosticsAreSteppedThroughAndListed(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\nthree\n")
	inside(a).Regions.SetFocus(regions.FocusEditor)
	path := a.Facts().Cur.Text().Buf.Path
	at := lspdata.Position{Line: 1, Character: 1}
	a.HandleEvent(event.LspEventMsg(lsp.Event{
		Server: "s", Message: "", URI: lspdata.URI(path), Err: nil, Edit: nil, Document: "", Resolved: nil,
		Diagnostics: []lspdata.Diagnostic{{
			Range:           lspdata.Range{Start: at, End: at},
			Severity:        2,
			Message:         "hm",
			Source:          "",
			Code:            nil,
			Data:            nil,
			CodeDescription: nil,
		}},
	}))
	pressKeys(a, "]", "d")
	if got := a.Facts().Cur.Text().Buf.Cur; got != (buffer.Pos{Row: 1, Col: 1}) || inside(a).Status.Msg().String() != "hm" || !inside(a).Desk.Follows() {
		t.Errorf("step: %+v, said %s", got, inside(a).Status.Msg())
	}
	a.Facts().Cur.Text().Buf.Cur = buffer.Pos{Row: 0, Col: 0}
	state.SpaceMode(a.State, "l", "d")
	if len(inside(a).Pal.Rows()) != 1 || inside(a).Pal.Rows()[0].Label.String() != "a.txt:2 hm" {
		t.Fatalf("list: %+v", inside(a).Pal.Rows())
	}
	inside(a).Pal.Picked(0)
	if got := a.Facts().Cur.Text().Buf.Cur.Row; got != 1 {
		t.Errorf("picked: row %d", got)
	}
}

func TestTypingWithoutLanguageServerIsSilent(t *testing.T) {
	a := newCoreWithText(t, "")
	inside(a).Regions.SetFocus(regions.FocusEditor)
	pressKeys(a, "i", "a", "b", "c")
	if got := a.Facts().Cur.Text().Buf.Text(); got != "abc" {
		t.Fatalf("text = %q, want %q", got, "abc")
	}
	if inside(a).Status.Bad() {
		t.Fatalf("typing reported an error: %q", inside(a).Status.Msg())
	}
}
