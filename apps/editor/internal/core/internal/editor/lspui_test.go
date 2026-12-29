package editor

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/port/lsp/lsptest"
)

// answered is a core with text in insert mode, the cursor at its end, and the
// completion list of its last word open with one candidate.
func answered(t *testing.T, text, insert string, format int) *State {
	t.Helper()
	a := newCoreWithText(t, "")
	a.Focus = FocusEditor
	a.EditKeys.Mode = editkeys.Insert
	b := a.CurText().Buf
	b.Insert(text)
	a.HandleEvent(CompletionMsg{Buf: b, Start: lspui.WordStart(b), Items: []lspdata.CompletionItem{{
		Label:            insert,
		Detail:           "",
		Kind:             0,
		InsertText:       insert,
		FilterText:       "",
		SortText:         "",
		TextEdit:         nil,
		InsertTextFormat: format,
	}}})
	if !a.Completing() {
		t.Fatal("no completion list")
	}
	return a
}

func TestAcceptedCompletionGoesIntoTheFile(t *testing.T) {
	a := answered(t, "x = fo", "foo", 0)
	pressKeys(a, "enter")
	if got := a.CurText().Buf.Text(); got != "x = foo" || a.LspUI.Comp != nil || !a.Follow {
		t.Errorf("text = %q, list %+v, follow %v", got, a.LspUI.Comp, a.Follow)
	}

	a = answered(t, "fo", "foo(${1:a})", 2)
	pressKeys(a, "enter")
	if got := a.CurText().Buf.Text(); got != "foo(a)" || !a.snip.Open() {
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
	if !a.Completing() {
		t.Error("the list closed inside its word")
	}
	erase()
	erase()
	if a.LspUI.Comp != nil {
		t.Error("the list stays after its word was erased")
	}

	help := lspdata.SignatureHelp{Label: "f()", ParamStart: 0, ParamEnd: 0}
	pressKeys(a, "f", "(")
	a.HandleEvent(signatureMsg{Asked: a.LspUI.Sig.Ask(a.CurText().Buf, false), Help: &help})
	if !a.sigVisible() {
		t.Fatal("no signature")
	}
	if pressKeys(a, ")"); a.sigVisible() {
		t.Error("the signature stays after the call was closed")
	}
}

func TestRepliesWithNothingToShowAreSaid(t *testing.T) {
	a := newCoreWithText(t, "x\n")
	a.HandleEvent(HoverMsg{Text: "", Mouse: nil, Cursor: lspui.AtCursor(a.CurText().Buf)})
	if a.Status.Msg.Key != "app.nohover" || a.Status.Err {
		t.Errorf("hover: %+v", a.Status)
	}
	a.HandleEvent(signatureMsg{Asked: a.LspUI.Sig.Ask(a.CurText().Buf, true), Help: nil})
	if a.Status.Msg.Key != "sig.none" || a.Status.Err {
		t.Errorf("signature: %+v", a.Status)
	}
}

func TestPointerOnAWordWaitsBeforeItsHover(t *testing.T) {
	a := newCoreWithText(t, "word\n")
	effs := a.pointerRests(buffer.Pos{Row: 0, Col: 1}, lspui.NewWordSpan(0, 0, 4), true, false)
	if len(effs) != 1 {
		t.Fatalf("effects = %#v", effs)
	}
	timer, ok := effs[0].(StartTimer)
	if !ok {
		t.Fatalf("effects = %#v", effs)
	}
	if d, ok := timer.Fire.(HoverDwell); !ok || d.Seq != a.LspUI.Hover.Seq {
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
	a.Lsp.Launch = lsptest.Start(map[string]any{
		"completionProvider":      map[string]any{},
		"definitionProvider":      true,
		"codeActionProvider":      map[string]any{"resolveProvider": true},
		"workspaceSymbolProvider": true,
	}, answer)
	t.Cleanup(a.Lsp.StopAll)
	resized(a, 100, 30)
	if !a.OpenFile(f) {
		t.Fatal("a.go did not open")
	}
	a.Focus = FocusEditor
	ready(t, a, a.CurText())
	return a
}

// ask makes the request that effs asks for and hands the core its reply.
func ask(t *testing.T, a *State, effs []Effect) []Effect {
	t.Helper()
	if len(effs) != 1 {
		t.Fatalf("effects = %#v (%s)", effs, a.Status.Msg)
	}
	r, ok := effs[0].(RunLSP)
	if !ok {
		t.Fatalf("effects = %#v", effs)
	}
	ctx, cancel := context.WithTimeout(t.Context(), LspTimeout)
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
	return map[string]any{"uri": lspdata.URI(a.CurText().Buf.Path), "range": lspdata.Range{Start: at, End: at}}
}

func TestDefinitionIsGoneTo(t *testing.T) {
	var a *State
	var found []any
	a = withServer(t, "package a\n\nvar x int\nvar y int\n", func(string, json.RawMessage) any { return found })
	ask(t, a, a.gotoDefinition(a.Cur()))
	if a.Status.Msg.String() != "lspui.notfound(lspui.definition())" || !a.Status.Err {
		t.Errorf("none: %+v", a.Status)
	}
	found = []any{place(a, 2)}
	ask(t, a, a.gotoDefinition(a.Cur()))
	if got := a.CurText().Buf.Cur.Row; got != 2 || a.Pal.Open {
		t.Errorf("one: row %d, list %v", got, a.Pal.Open)
	}
	a.CurText().Buf.Cur.Row = 0
	found = []any{place(a, 2), place(a, 3)}
	ask(t, a, a.gotoDefinition(a.Cur()))
	if !a.Pal.Open || len(a.Pal.Rows) != 2 || a.Pal.Rows[1].Label.String() != "a.go:4" || a.Pal.Rows[1].Detail.String() != "var y int" {
		t.Fatalf("two: %+v", a.Pal.Rows)
	}
	a.Pal.OnPick(1)
	if got := a.CurText().Buf.Cur.Row; got != 3 {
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
				lspdata.URI(a.CurText().Buf.Path): []lspdata.TextEdit{{Range: lspdata.Range{Start: start, End: end}, NewText: "b"}},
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
	ask(t, a, a.codeAction())
	if len(a.Pal.Rows) != 2 || a.Pal.Rows[0].Label.String() != "fix" {
		t.Fatalf("list: %+v", a.Pal.Rows)
	}
	effs := ask(t, a, a.Pal.OnPick(0))
	if got := a.CurText().Buf.Text(); got != "package b\n" {
		t.Errorf("text = %q", got)
	}
	ask(t, a, effs)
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
	a.workspaceSymbols()
	effs := a.HandlePaste(keys.Paste{Content: "r"})
	if len(effs) != 1 {
		t.Fatalf("effects = %#v", effs)
	}
	timer, ok := effs[0].(StartTimer)
	if !ok {
		t.Fatalf("effects = %#v", effs)
	}
	ask(t, a, a.HandleEvent(timer.Fire))
	if len(a.Pal.Rows) != 1 || a.Pal.Rows[0].Label.String() != "run" || a.Pal.Rows[0].Detail.String() != "sym.function()  a.go:3" {
		t.Fatalf("list: %+v", a.Pal.Rows)
	}
	a.Pal.Close()
	if effs := a.HandleEvent(timer.Fire); effs != nil {
		t.Errorf("the closed list asks: %#v", effs)
	}
	a.Pal.OnPick(0)
	if got := a.CurText().Buf.Cur.Row; got != 2 {
		t.Errorf("picked: row %d", got)
	}
}

func TestDiagnosticsAreSteppedThroughAndListed(t *testing.T) {
	a := newCoreWithText(t, "one\ntwo\nthree\n")
	a.Focus = FocusEditor
	path := a.CurText().Buf.Path
	at := lspdata.Position{Line: 1, Character: 1}
	a.Lsp.Diags[path] = map[string][]lspdata.Diagnostic{"s": {{
		Range:           lspdata.Range{Start: at, End: at},
		Severity:        2,
		Message:         "hm",
		Source:          "",
		Code:            nil,
		Data:            nil,
		CodeDescription: nil,
	}}}
	pressKeys(a, "]", "d")
	if got := a.CurText().Buf.Cur; got != (buffer.Pos{Row: 1, Col: 1}) || a.Status.Msg.String() != "hm" || !a.Follow {
		t.Errorf("step: %+v, said %s", got, a.Status.Msg)
	}
	a.CurText().Buf.Cur = buffer.Pos{Row: 0, Col: 0}
	a.diagnosticPicker()
	if len(a.Pal.Rows) != 1 || a.Pal.Rows[0].Label.String() != "a.txt:2 hm" {
		t.Fatalf("list: %+v", a.Pal.Rows)
	}
	a.Pal.OnPick(0)
	if got := a.CurText().Buf.Cur.Row; got != 1 {
		t.Errorf("picked: row %d", got)
	}
}

// The line of a place in a file that is not open is read from the file, which a
// device is not.
func TestLineOfReadsOnlyRegularFiles(t *testing.T) {
	zero := filepath.Join(t.TempDir(), "zero")
	if err := os.Symlink("/dev/zero", zero); err != nil {
		t.Fatal(err)
	}
	if got := newCoreAt(t.TempDir(), "").lineOf(zero, 0); got != "" {
		t.Errorf("read /dev/zero: %q", got)
	}
}

func TestTypingWithoutLanguageServerIsSilent(t *testing.T) {
	a := newCoreWithText(t, "")
	a.Focus = FocusEditor
	pressKeys(a, "i", "a", "b", "c")
	if got := a.CurText().Buf.Text(); got != "abc" {
		t.Fatalf("text = %q, want %q", got, "abc")
	}
	if a.Status.Err {
		t.Fatalf("typing reported an error: %q", a.Status.Msg)
	}
}
