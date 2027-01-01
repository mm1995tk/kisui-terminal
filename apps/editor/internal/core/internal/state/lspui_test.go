package state

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp/lsptest"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

// answered is a core with text in insert mode, the cursor at its end, and the
// completion list of its last word open with one candidate.
func answered(t *testing.T, text, insert string, format int) *State {
	t.Helper()
	a := newCoreWithText(t, "")
	a.regions.SetFocus(regions.FocusEditor)
	a.editKeys.StartInsert()
	b := a.desk.CurText().Buf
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
	if !a.lang.Completing(&a.desk) {
		t.Fatal("no completion list")
	}
	return a
}

func TestAcceptedCompletionGoesIntoTheFile(t *testing.T) {
	a := answered(t, "x = fo", "foo", 0)
	pressKeys(a, "enter")
	if got := a.desk.CurText().Buf.Text(); got != "x = foo" || a.lang.Popups().Completion() != nil || !a.desk.Follows() {
		t.Errorf("text = %q, list %+v, follow %v", got, a.lang.Popups().Completion(), a.desk.Follows())
	}

	a = answered(t, "fo", "foo(${1:a})", 2)
	pressKeys(a, "enter")
	if got := a.desk.CurText().Buf.Text(); got != "foo(a)" || !a.snip.Open() {
		t.Errorf("snippet: text = %q, being filled in: %v", got, a.snip.Open())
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
	if !a.lang.Completing(&a.desk) {
		t.Error("the list closed inside its word")
	}
	erase()
	erase()
	if a.lang.Popups().Completion() != nil {
		t.Error("the list stays after its word was erased")
	}

	help := lspdata.SignatureHelp{Label: "f()", ParamStart: 0, ParamEnd: 0}
	pressKeys(a, "f", "(")
	a.HandleEvent(event.LSPReply{Reply: language.Signature{Asked: a.lang.Popups().Sig().Ask(a.desk.CurText().Buf, false), Help: &help}})
	if !a.lang.SignatureShown(&a.desk) {
		t.Fatal("no signature")
	}
	if pressKeys(a, ")"); a.lang.SignatureShown(&a.desk) {
		t.Error("the signature stays after the call was closed")
	}
}

func TestRepliesWithNothingToShowAreSaid(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.HandleEvent(event.LSPReply{Reply: language.Hover{Text: "", Mouse: nil, Cursor: lspui.AtCursor(a.desk.CurText().Buf)}})
	if !dicttest.Is(a.status.Msg(), dict.Dict.NoHover) || a.status.Bad() {
		t.Errorf("hover: %+v", a.status)
	}
	a.HandleEvent(event.LSPReply{Reply: language.Signature{Asked: a.lang.Popups().Sig().Ask(a.desk.CurText().Buf, true), Help: nil}})
	if !dicttest.Is(a.status.Msg(), dict.Dict.SignatureNone) || a.status.Bad() {
		t.Errorf("signature: %+v", a.status)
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
	if d, ok := timer.Fire.(event.HoverDwell); !ok || d.Seq != *lspui.HoverPartsForTest(a.lang.Popups()).Seq {
		t.Errorf("the timer fires %#v", timer.Fire)
	}
}

// withServer is a core on a.go, which holds src, whose language server has
// every capability and answers with answer.
func withServer(t *testing.T, src string, answer lsptest.Answer) *State {
	t.Helper()
	dir := t.TempDir()
	f := filepath.Join(dir, "a.go")
	if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newCoreAt(dir, "")
	language.ServersForTest(&a.lang).Launch = lsptest.Start(map[string]any{
		"completionProvider":      map[string]any{},
		"definitionProvider":      true,
		"codeActionProvider":      map[string]any{"resolveProvider": true},
		"workspaceSymbolProvider": true,
	}, answer)
	t.Cleanup(language.ServersForTest(&a.lang).StopAll)
	resized(a, 100, 30)
	if !a.files().Open(f) {
		t.Fatal("a.go did not open")
	}
	a.regions.SetFocus(regions.FocusEditor)
	ready(t, a, a.desk.CurText())
	return a
}

// ready waits until the servers of tab have started.
func ready(t *testing.T, a *State, tab *desk.Tab) {
	t.Helper()
	cs, _ := language.ServersForTest(&a.lang).Clients(tab.Lang(), tab.Buf.Path, tab.Servers())
	for _, c := range cs {
		select {
		case <-c.Ready():
		case <-time.After(5 * time.Second):
			t.Fatalf("%s did not initialize", c.Name)
		}
	}
}

// request makes the request that effs asks for and hands the core its reply.
func request(t *testing.T, a *State, effs []event.Effect) []event.Effect {
	t.Helper()
	if len(effs) != 1 {
		t.Fatalf("effects = %#v (%s)", effs, a.status.Msg())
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
func place(a *State, row int) map[string]any {
	at := lspdata.Position{Line: row, Character: 0}
	return map[string]any{"uri": lspdata.URI(a.desk.CurText().Buf.Path), "range": lspdata.Range{Start: at, End: at}}
}

func TestDefinitionIsGoneTo(t *testing.T) {
	var a *State
	var found []any
	a = withServer(t, "package a\n\nvar x int\nvar y int\n", func(string, json.RawMessage) any { return found })
	request(t, a, a.language().Did(a.lang.Definition(&a.desk, a.desk.Cur())))
	if a.status.Msg().String() != dict.Current().LSPNotFound(msg.T(dict.Dict.LSPDefinition)) || !a.status.Bad() {
		t.Errorf("none: %+v", a.status)
	}
	found = []any{place(a, 2)}
	request(t, a, a.language().Did(a.lang.Definition(&a.desk, a.desk.Cur())))
	if got := a.desk.CurText().Buf.Cur.Row; got != 2 || a.pal.Open() {
		t.Errorf("one: row %d, list %v", got, a.pal.Open())
	}
	a.desk.CurText().Buf.Cur.Row = 0
	found = []any{place(a, 2), place(a, 3)}
	request(t, a, a.language().Did(a.lang.Definition(&a.desk, a.desk.Cur())))
	if !a.pal.Open() || len(a.pal.Rows()) != 2 || a.pal.Rows()[1].Label.String() != "a.go:4" || a.pal.Rows()[1].Detail.String() != "var y int" {
		t.Fatalf("two: %+v", a.pal.Rows())
	}
	a.pal.Picked(1)
	if got := a.desk.CurText().Buf.Cur.Row; got != 3 {
		t.Errorf("picked: row %d", got)
	}
}

// The action that is picked goes back to its server for its edit, the edit is
// made, and the server runs its command.
func TestCodeActionIsResolvedAndRun(t *testing.T) {
	ran := make(chan string, 1)
	var a *State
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
				lspdata.URI(a.desk.CurText().Buf.Path): []lspdata.TextEdit{{Range: lspdata.Range{Start: start, End: end}, NewText: "b"}},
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
	request(t, a, a.language().CodeAction())
	if len(a.pal.Rows()) != 2 || a.pal.Rows()[0].Label.String() != "fix" {
		t.Fatalf("list: %+v", a.pal.Rows())
	}
	effs := request(t, a, a.pal.Picked(0))
	if got := a.desk.CurText().Buf.Text(); got != "package b\n" {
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
	var a *State
	a = withServer(t, "package a\n\nfunc run() {}\n", func(_ string, params json.RawMessage) any {
		var p struct{ Query string }
		json.Unmarshal(params, &p)
		return []any{map[string]any{"name": p.Query + "un", "kind": 12, "location": place(a, 2)}}
	})
	a.language().WorkspaceSymbols()
	effs := a.HandlePaste(keys.Paste{Content: "r"})
	if len(effs) != 1 {
		t.Fatalf("effects = %#v", effs)
	}
	timer, ok := effs[0].(event.StartTimer)
	if !ok {
		t.Fatalf("effects = %#v", effs)
	}
	request(t, a, a.HandleEvent(timer.Fire))
	if len(a.pal.Rows()) != 1 || a.pal.Rows()[0].Label.String() != "run" || a.pal.Rows()[0].Detail.String() != dict.Current().SymbolFunction()+"  a.go:3" {
		t.Fatalf("list: %+v", a.pal.Rows())
	}
	a.pal.Close()
	if effs := a.HandleEvent(timer.Fire); effs != nil {
		t.Errorf("the closed list asks: %#v", effs)
	}
	a.pal.Picked(0)
	if got := a.desk.CurText().Buf.Cur.Row; got != 2 {
		t.Errorf("picked: row %d", got)
	}
}

func TestDiagnosticsAreSteppedThroughAndListed(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\nthree\n")
	a.regions.SetFocus(regions.FocusEditor)
	path := a.desk.CurText().Buf.Path
	at := lspdata.Position{Line: 1, Character: 1}
	language.ServersForTest(&a.lang).Diags[path] = map[string][]lspdata.Diagnostic{"s": {{
		Range:           lspdata.Range{Start: at, End: at},
		Severity:        2,
		Message:         "hm",
		Source:          "",
		Code:            nil,
		Data:            nil,
		CodeDescription: nil,
	}}}
	pressKeys(a, "]", "d")
	if got := a.desk.CurText().Buf.Cur; got != (buffer.Pos{Row: 1, Col: 1}) || a.status.Msg().String() != "hm" || !a.desk.Follows() {
		t.Errorf("step: %+v, said %s", got, a.status.Msg())
	}
	a.desk.CurText().Buf.Cur = buffer.Pos{Row: 0, Col: 0}
	a.language().Did(a.lang.ListDiagnostics())
	if len(a.pal.Rows()) != 1 || a.pal.Rows()[0].Label.String() != "a.txt:2 hm" {
		t.Fatalf("list: %+v", a.pal.Rows())
	}
	a.pal.Picked(0)
	if got := a.desk.CurText().Buf.Cur.Row; got != 1 {
		t.Errorf("picked: row %d", got)
	}
}

func TestTypingWithoutLanguageServerIsSilent(t *testing.T) {
	a := newCoreWithText(t, "")
	a.regions.SetFocus(regions.FocusEditor)
	pressKeys(a, "i", "a", "b", "c")
	if got := a.desk.CurText().Buf.Text(); got != "abc" {
		t.Fatalf("text = %q, want %q", got, "abc")
	}
	if a.status.Bad() {
		t.Fatalf("typing reported an error: %q", a.status.Msg())
	}
}
