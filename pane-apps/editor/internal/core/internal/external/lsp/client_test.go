package lsp_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp/lsptest"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict/dicttest"
)

// running is the settings of a server that is started with command.
func running(command string, args ...string) *settings.Server {
	s := settings.Server{
		Name: "fake", Command: command, Args: args, Env: nil, Config: nil, Customized: false, CommandChosen: false,
	}
	return &s
}

// answering is a client whose server answers the requests of method with result, in JSON.
func answering(t *testing.T, method, result string) *lsp.Client {
	t.Helper()
	return ready(t, nil, func(asked string, _ json.RawMessage) any {
		if asked != method {
			t.Errorf("asked %s, want %s", asked, method)
		}
		return json.RawMessage(result)
	})
}

// ready is a client of a server with capabilities that answers with answer.
func ready(t *testing.T, capabilities map[string]any, answer lsptest.Answer) *lsp.Client {
	t.Helper()
	c, err := lsptest.Start(capabilities, answer)(running("fake"), t.TempDir(), make(chan lsp.Event, 16))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Stop)
	<-c.Ready()
	return c
}

// start is the start of a file, where the tests ask when the place does not matter.
var start = lspdata.Position{Line: 0, Character: 0}

func TestHover(t *testing.T) {
	cases := []struct{ in, want string }{
		{in: `null`, want: ""},
		{in: `"plain"`, want: "plain"},
		{in: `{"kind":"markdown","value":"~~~go\nx\n~~~"}`, want: "~~~go\nx\n~~~"},
		{in: `{"language":"go","value":"x"}`, want: "x"},
		{in: `["a",{"kind":"plaintext","value":"b"}]`, want: "a\n\nb"},
	}
	for _, c := range cases {
		got, err := answering(t, "textDocument/hover", `{"contents":`+c.in+`}`).Hover(t.Context(), "/a.go", start)
		if got != c.want || err != nil {
			t.Errorf("%s: %q, %v, want %q", c.in, got, err, c.want)
		}
	}
}

func TestCodeActions(t *testing.T) {
	uri := "file:///a.go"
	got, err := answering(t, "textDocument/codeAction", `[
		{"title":"Fix","kind":"quickfix","isPreferred":true,
			"edit":{"documentChanges":[{"textDocument":{"uri":"`+uri+`","version":1},"edits":[{"range":{"start":{"line":1,"character":0},"end":{"line":1,"character":3}},"newText":"x"}]}]}},
		{"title":"No","disabled":{"reason":"r"}},
		{"title":"Extract","kind":"refactor","command":{"title":"Extract","command":"x.extract","arguments":[1]}},
		{"title":"Run","command":"x.run","arguments":["a"]}]`,
	).CodeActions(t.Context(), "/a.go", lspdata.Range{Start: start, End: start}, nil)
	if err != nil || len(got) != 3 {
		t.Fatalf("got %+v, %v, want the three that are not disabled", got, err)
	}
	if a := got[0]; a.Title != "Fix" || a.Kind != "quickfix" || !a.IsPreferred || len(a.Edit[uri]) != 1 || a.Command != nil {
		t.Errorf("action with edit: %+v", a)
	}
	if a := got[1]; a.Title != "Extract" || a.Edit != nil || a.Command == nil || a.Command.Command != "x.extract" || len(a.Command.Arguments) != 1 {
		t.Errorf("action with command: %+v", a)
	}
	// A bare Command: "command" is the command's name.
	if a := got[2]; a.Command == nil || a.Command.Command != "x.run" || a.Command.Title != "Run" {
		t.Errorf("bare command: %+v", a)
	}
}

func TestRename(t *testing.T) {
	got, err := answering(t, "textDocument/rename", `{"changes":{"file:///a.go":[{"range":{"start":{"line":0,"character":0},"end":{"line":0,"character":0}},"newText":"x"}]},
		"documentChanges":[{"kind":"create","uri":"file:///b.go"}]}`).Rename(t.Context(), "/a.go", start, "x")
	if err != nil || len(got) != 1 || len(got["file:///a.go"]) != 1 {
		t.Errorf("got %+v, %v", got, err)
	}
}

// symbolsOf is the symbols of the file /a.go when the server answers with result.
func symbolsOf(t *testing.T, result string) []lspdata.Symbol {
	t.Helper()
	got, err := answering(t, "textDocument/documentSymbol", result).DocumentSymbols(t.Context(), "/a.go")
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestDocumentSymbolsNested(t *testing.T) {
	got := symbolsOf(t, `[
		{"name":"Server","kind":23,"range":{"start":{"line":0,"character":0},"end":{"line":9,"character":1}},
		 "selectionRange":{"start":{"line":0,"character":5},"end":{"line":0,"character":11}},
		 "children":[{"name":"Start","kind":6,"range":{"start":{"line":2,"character":0},"end":{"line":4,"character":1}},
		   "selectionRange":{"start":{"line":2,"character":10},"end":{"line":2,"character":15}}}]}]`)
	if len(got) != 2 || got[0].Name != "Server" || got[0].Range.Start.Character != 5 ||
		got[1].Name != "Start" || got[1].Container != "Server" || got[1].URI != "file:///a.go" {
		t.Errorf("got %+v", got)
	}
}

func TestDocumentSymbolsFlat(t *testing.T) {
	got := symbolsOf(t, `[
		{"name":"b","kind":12,"containerName":"pkg","location":{"uri":"file:///a.go","range":{"start":{"line":5,"character":0},"end":{"line":6,"character":0}}}},
		{"name":"a","kind":13,"location":{"uri":"file:///a.go","range":{"start":{"line":1,"character":0},"end":{"line":1,"character":3}}}}]`)
	if len(got) != 2 || got[0].Name != "a" || got[1].Name != "b" || got[1].Container != "pkg" || got[1].Range.Start.Line != 5 {
		t.Errorf("got %+v", got)
	}
	if got := symbolsOf(t, `null`); len(got) != 0 {
		t.Errorf("null: %+v", got)
	}
}

func TestWorkspaceSymbols(t *testing.T) {
	// A WorkspaceSymbol's location may carry only the uri.
	got, err := answering(t, "workspace/symbol", `[{"name":"X","kind":5,"location":{"uri":"file:///x.go"}}]`).WorkspaceSymbols(t.Context(), "X")
	if err != nil || len(got) != 1 || got[0].URI != "file:///x.go" || !dicttest.Is(lspdata.SymbolKindName(got[0].Kind), dict.Dict.SymbolClass) {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestSignatureHelp(t *testing.T) {
	help := func(result string) *lspdata.SignatureHelp {
		t.Helper()
		h, err := answering(t, "textDocument/signatureHelp", result).SignatureHelp(t.Context(), "/a.go", start)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	// Offsets into the label (UTF-16).
	h := help(`{"signatures":[{"label":"f(a int, b string)","parameters":[{"label":[2,7]},{"label":[9,17]}]}],"activeParameter":1}`)
	if h == nil || h.Label != "f(a int, b string)" || h.ParamStart != 9 || h.ParamEnd != 17 {
		t.Errorf("offsets: %+v", h)
	}

	// Parameter given as text; the signature's own activeParameter wins.
	h = help(`{"signatures":[{"label":"f(あ int, b string)","activeParameter":0,"parameters":[{"label":"あ int"},{"label":"b string"}]}],"activeParameter":1}`)
	if h == nil || h.ParamStart != 2 || h.ParamEnd != 7 {
		t.Errorf("text label: %+v", h)
	}

	// No active parameter: still shows the signature.
	h = help(`{"signatures":[{"label":"f()"}]}`)
	if h == nil || h.ParamStart != -1 {
		t.Errorf("no parameter: %+v", h)
	}

	for _, in := range []string{`null`, `{"signatures":[]}`} {
		if h := help(in); h != nil {
			t.Errorf("%s: got %+v, want nil", in, h)
		}
	}
}

// tokensOf is the semantic tokens that a server answers with data.
func tokensOf(t *testing.T, data ...int) []lspdata.SemanticToken {
	t.Helper()
	c := ready(t, map[string]any{"semanticTokensProvider": map[string]any{
		"full": true,
		"legend": map[string]any{
			"tokenTypes":     []string{"type", "function", "variable"},
			"tokenModifiers": []string{"declaration", "readonly"},
		},
	}}, func(string, json.RawMessage) any { return map[string]any{"data": data} })
	got, err := c.SemanticTokens(t.Context(), "/x.go")
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestSemanticTokens(t *testing.T) {
	got := tokensOf(
		t,
		0, 5, 3, 1, 1, // line 0, col 5
		0, 4, 2, 2, 3, // same line: col 9, both modifiers
		2, 1, 4, 0, 0, // two lines down: col is absolute (1)
		0, 0, 1, 9, 0, // unknown type index
	)
	want := []lspdata.SemanticToken{
		{Line: 0, StartChar: 5, Length: 3, Type: "function", Modifiers: []string{"declaration"}},
		{Line: 0, StartChar: 9, Length: 2, Type: "variable", Modifiers: []string{"declaration", "readonly"}},
		{Line: 2, StartChar: 1, Length: 4, Type: "type", Modifiers: nil},
		{Line: 2, StartChar: 1, Length: 1, Type: "", Modifiers: nil},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	if got := tokensOf(t, 1, 2, 3); got != nil {
		t.Fatalf("incomplete data gives %+v, want nothing", got)
	}
}

// A server that does not say that it gives the tokens of a whole file is not asked.
func TestSemanticTokensNotAsked(t *testing.T) {
	for _, capabilities := range []map[string]any{
		nil,
		{"semanticTokensProvider": map[string]any{"range": true}},
		{"semanticTokensProvider": map[string]any{"full": false}},
	} {
		c := ready(t, capabilities, func(method string, _ json.RawMessage) any {
			t.Errorf("%v: asked %s", capabilities, method)
			return nil
		})
		if got, err := c.SemanticTokens(t.Context(), "/x.go"); got != nil || err != nil {
			t.Errorf("%v: got %v, %v", capabilities, got, err)
		}
	}
}

// piped is a client of the server that answers what it reads from r on w.
func piped(t *testing.T, events chan<- lsp.Event) (c *lsp.Client, r *bufio.Reader, w io.Writer) {
	t.Helper()
	fromServer, toClient := io.Pipe()
	fromClient, toServer := io.Pipe()
	t.Cleanup(func() { toServer.Close(); toClient.Close(); fromClient.Close(); fromServer.Close() })
	return lsp.Connect(running("fake"), t.TempDir(), fromServer, toServer, events), bufio.NewReader(fromClient), toClient
}

// request is what a server needs to know of a message of the client. ID is nil for a
// notification.
type request struct {
	ID     *int   `json:"id"`
	Method string `json:"method"`
}

// next is the next message of the client, false when it has gone.
func next(r *bufio.Reader) (m request, ok bool) {
	body, err := received(r)
	return m, err == nil && json.Unmarshal(body, &m) == nil
}

// answer answers the request m with member, its "result" or "error".
func answer(w io.Writer, m request, member string) {
	reply := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,%s}`, *m.ID, member)
	fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(reply), reply)
}

// A message whose header cannot be trusted is not read: the server is given up, and so is
// what waits for it.
func TestMessageWithABadHeader(t *testing.T) {
	for _, bad := range []string{
		"Content-Length: -1\r\n\r\n",
		"Content-Length: 99999999999\r\n\r\n",
		"Content-Length: x\r\n\r\n",
		"Content-Type: a\r\n\r\n{}",
		"Content-Length: 2" + strings.Repeat(" ", 4096) + "\r\n\r\n{}",
	} {
		c, r, w := piped(t, make(chan lsp.Event, 16))
		go io.Copy(io.Discard, r)
		go io.WriteString(w, "Content-Length: 2\r\n\r\n{}"+bad)
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		if err := c.Call(ctx, "x", nil, nil); err == nil || ctx.Err() != nil {
			t.Errorf("%.40q: read, want refused", bad)
		}
		cancel()
	}
}

// A server that breaks the framing is stopped, so that a waiting request
// returns instead of waiting for its answer forever.
func TestBrokenFramingStopsTheServer(t *testing.T) {
	c, err := lsp.Start(running("sh", "-c", `printf 'Content-Length: nope\r\n\r\n'; exec sleep 60`), t.TempDir(), make(chan lsp.Event, 16))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	err = c.Call(ctx, "textDocument/hover", nil, nil)
	if err == nil || ctx.Err() != nil {
		t.Fatalf("Call = %v, ctx = %v; want it to end because the server stopped", err, ctx.Err())
	}
}

// A document notification called before the server is initialized, or right
// after, goes out in the order it was called: didOpen before didChange.
func TestDocumentNotificationsKeepTheirOrder(t *testing.T) {
	for range 200 {
		c, r, w := piped(t, make(chan lsp.Event, 16))
		methods := make(chan string, 16)
		go func() {
			defer close(methods)
			for {
				m, ok := next(r)
				switch {
				case !ok:
					return
				case m.Method == "initialize":
					answer(w, m, `"result":{"capabilities":{}}`)
				default:
					methods <- m.Method
				}
			}
		}()
		c.DidOpen("/a.go", "go", "old", 1)
		<-c.Ready()
		c.DidChange("/a.go", "new", 2)
		c.DidSave("/a.go")
		c.DidClose("/a.go")
		want := []string{"initialized", "textDocument/didOpen", "textDocument/didChange", "textDocument/didSave", "textDocument/didClose"}
		var got []string
		for len(got) < len(want) {
			select {
			case m, ok := <-methods:
				if !ok {
					t.Fatalf("server ended early: %v", got)
				}
				got = append(got, m)
			case <-time.After(5 * time.Second):
				t.Fatalf("timed out: %v", got)
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

// A server that fails to initialize is told of no document, and the client does not keep
// the texts for it: neither those from before it failed nor those from after.
func TestFailedInitializationDropsTheDocuments(t *testing.T) {
	events := make(chan lsp.Event, 16)
	c, r, w := piped(t, events)
	fail, methods := make(chan struct{}), make(chan string, 16)
	go func() {
		for {
			m, ok := next(r)
			if !ok {
				return
			}
			methods <- m.Method
			if m.Method == "initialize" {
				<-fail
				answer(w, m, `"error":{"code":-32603,"message":"boom"}`)
			}
		}
	}()
	const files, size = 16, 1 << 20
	text := func() string { return strings.Repeat("x", size) }
	before := heap()
	for i := range files {
		c.DidOpen(fmt.Sprintf("/%d.go", i), "go", text(), 1)
	}
	close(fail)
	select {
	case ev := <-events:
		if ev.Err == nil {
			t.Fatalf("event = %+v, want an initialization error", ev)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no initialization error")
	}
	if kept := heap() - before; kept > files*size/2 {
		t.Errorf("%d bytes of the opened texts are kept", kept)
	}
	before = heap()
	for i := range files {
		c.DidChange("/0.go", text(), i+2)
	}
	if kept := heap() - before; kept > files*size/2 {
		t.Errorf("%d bytes of the changed texts are kept", kept)
	}
	c.Notify("last", nil)
	for _, want := range []string{"initialize", "last"} {
		if got := <-methods; got != want {
			t.Errorf("the server is told %s, want %s", got, want)
		}
	}
}

// heap is how many bytes are in use.
func heap() int64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return int64(m.HeapAlloc)
}
