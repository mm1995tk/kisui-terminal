package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict/dicttest"
)

func TestHoverText(t *testing.T) {
	cases := []struct{ in, want string }{
		{in: `null`, want: ""},
		{in: `"plain"`, want: "plain"},
		{in: `{"kind":"markdown","value":"~~~go\nx\n~~~"}`, want: "~~~go\nx\n~~~"},
		{in: `{"language":"go","value":"x"}`, want: "x"},
		{in: `["a",{"kind":"plaintext","value":"b"}]`, want: "a\n\nb"},
	}
	for _, c := range cases {
		if got := hoverText(json.RawMessage(c.in)); got != c.want {
			t.Errorf("hoverText(%s) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseCodeAction(t *testing.T) {
	uri := "file:///a.go"
	a, ok := parseCodeAction(json.RawMessage(`{"title":"Fix","kind":"quickfix","isPreferred":true,
		"edit":{"documentChanges":[{"textDocument":{"uri":"` + uri + `","version":1},"edits":[{"range":{"start":{"line":1,"character":0},"end":{"line":1,"character":3}},"newText":"x"}]}]}}`))
	if !ok || a.Title != "Fix" || a.Kind != "quickfix" || !a.IsPreferred || len(a.Edit[uri]) != 1 || a.Command != nil {
		t.Errorf("action with edit: %+v %v", a, ok)
	}

	a, ok = parseCodeAction(json.RawMessage(`{"title":"Extract","kind":"refactor","command":{"title":"Extract","command":"x.extract","arguments":[1]}}`))
	if !ok || a.Edit != nil || a.Command == nil || a.Command.Command != "x.extract" || len(a.Command.Arguments) != 1 {
		t.Errorf("action with command: %+v %v", a, ok)
	}

	// A bare Command: "command" is the command's name.
	a, ok = parseCodeAction(json.RawMessage(`{"title":"Run","command":"x.run","arguments":["a"]}`))
	if !ok || a.Command == nil || a.Command.Command != "x.run" || a.Command.Title != "Run" {
		t.Errorf("bare command: %+v %v", a, ok)
	}

	if _, ok := parseCodeAction(json.RawMessage(`{"title":"No","disabled":{"reason":"r"}}`)); ok {
		t.Error("disabled action should be dropped")
	}
}

func TestParseWorkspaceEditChanges(t *testing.T) {
	we := parseWorkspaceEdit(json.RawMessage(`{"changes":{"file:///a.go":[{"range":{"start":{"line":0,"character":0},"end":{"line":0,"character":0}},"newText":"x"}]},
		"documentChanges":[{"kind":"create","uri":"file:///b.go"}]}`))
	if len(we) != 1 || len(we["file:///a.go"]) != 1 {
		t.Errorf("got %+v", we)
	}
}

func TestParseDocumentSymbolsNested(t *testing.T) {
	uri := "file:///a.go"
	got := parseDocumentSymbols(json.RawMessage(`[
		{"name":"Server","kind":23,"range":{"start":{"line":0,"character":0},"end":{"line":9,"character":1}},
		 "selectionRange":{"start":{"line":0,"character":5},"end":{"line":0,"character":11}},
		 "children":[{"name":"Start","kind":6,"range":{"start":{"line":2,"character":0},"end":{"line":4,"character":1}},
		   "selectionRange":{"start":{"line":2,"character":10},"end":{"line":2,"character":15}}}]}]`), uri)
	if len(got) != 2 || got[0].Name != "Server" || got[0].Range.Start.Character != 5 ||
		got[1].Name != "Start" || got[1].Container != "Server" || got[1].URI != uri {
		t.Errorf("got %+v", got)
	}
}

func TestParseDocumentSymbolsFlat(t *testing.T) {
	uri := "file:///a.go"
	got := parseDocumentSymbols(json.RawMessage(`[
		{"name":"b","kind":12,"containerName":"pkg","location":{"uri":"`+uri+`","range":{"start":{"line":5,"character":0},"end":{"line":6,"character":0}}}},
		{"name":"a","kind":13,"location":{"uri":"`+uri+`","range":{"start":{"line":1,"character":0},"end":{"line":1,"character":3}}}}]`), uri)
	if len(got) != 2 || got[0].Name != "a" || got[1].Name != "b" || got[1].Container != "pkg" || got[1].Range.Start.Line != 5 {
		t.Errorf("got %+v", got)
	}
	if got := parseDocumentSymbols(json.RawMessage(`null`), uri); len(got) != 0 {
		t.Errorf("null: %+v", got)
	}
}

func TestParseWorkspaceSymbols(t *testing.T) {
	// A WorkspaceSymbol's location may carry only the uri.
	got := parseSymbolInformation(json.RawMessage(`[{"name":"X","kind":5,"location":{"uri":"file:///x.go"}}]`), "")
	if len(got) != 1 || got[0].URI != "file:///x.go" || !dicttest.Is(lspdata.SymbolKindName(got[0].Kind), dict.Dict.SymbolClass) {
		t.Errorf("got %+v", got)
	}
}

func TestParseSignatureHelp(t *testing.T) {
	// Offsets into the label (UTF-16).
	h := parseSignatureHelp(json.RawMessage(`{"signatures":[{"label":"f(a int, b string)","parameters":[{"label":[2,7]},{"label":[9,17]}]}],"activeParameter":1}`))
	if h == nil || h.Label != "f(a int, b string)" || h.ParamStart != 9 || h.ParamEnd != 17 {
		t.Errorf("offsets: %+v", h)
	}

	// Parameter given as text; the signature's own activeParameter wins.
	h = parseSignatureHelp(json.RawMessage(`{"signatures":[{"label":"f(あ int, b string)","activeParameter":0,"parameters":[{"label":"あ int"},{"label":"b string"}]}],"activeParameter":1}`))
	if h == nil || h.ParamStart != 2 || h.ParamEnd != 7 {
		t.Errorf("text label: %+v", h)
	}

	// No active parameter: still shows the signature.
	h = parseSignatureHelp(json.RawMessage(`{"signatures":[{"label":"f()"}]}`))
	if h == nil || h.ParamStart != -1 {
		t.Errorf("no parameter: %+v", h)
	}

	for _, in := range []string{`null`, `{"signatures":[]}`} {
		if h := parseSignatureHelp(json.RawMessage(in)); h != nil {
			t.Errorf("%s: got %+v, want nil", in, h)
		}
	}
}

func TestDecodeSemanticTokens(t *testing.T) {
	types := []string{"type", "function", "variable"}
	mods := []string{"declaration", "readonly"}
	data := []int{
		0, 5, 3, 1, 1, // line 0, col 5
		0, 4, 2, 2, 3, // same line: col 9, both modifiers
		2, 1, 4, 0, 0, // two lines down: col is absolute (1)
		0, 0, 1, 9, 0, // unknown type index
	}
	got := decodeSemanticTokens(data, types, mods)
	want := []lspdata.SemanticToken{
		{Line: 0, StartChar: 5, Length: 3, Type: "function", Modifiers: []string{"declaration"}},
		{Line: 0, StartChar: 9, Length: 2, Type: "variable", Modifiers: []string{"declaration", "readonly"}},
		{Line: 2, StartChar: 1, Length: 4, Type: "type", Modifiers: nil},
		{Line: 2, StartChar: 1, Length: 1, Type: "", Modifiers: nil},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	if decodeSemanticTokens([]int{1, 2, 3}, types, mods) != nil {
		t.Fatal("incomplete data should yield nothing")
	}
}

func TestSemanticTokensUnsupported(t *testing.T) {
	client := Client{
		ready:              make(chan struct{}),
		caps:               map[string]any{},
		Name:               "",
		Root:               "",
		server:             nil,
		cmd:                nil,
		stdin:              nil,
		wmu:                sync.Mutex{},
		mu:                 sync.Mutex{},
		nextID:             0,
		wait:               nil,
		events:             nil,
		dead:               nil,
		dmu:                sync.Mutex{},
		opened:             false,
		failed:             false,
		queued:             nil,
		completionTriggers: "",
		signatureTriggers:  "",
		diags:              newDiagnosing(),
	}
	c := &client
	close(c.ready)
	got, err := c.SemanticTokens(context.Background(), "/x.go")
	if got != nil || err != nil {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestSemanticTokensNoFull(t *testing.T) {
	for _, p := range []map[string]any{{"range": true}, {"full": false}} {
		client := Client{
			ready:              make(chan struct{}),
			caps:               map[string]any{"semanticTokensProvider": p},
			Name:               "",
			Root:               "",
			server:             nil,
			cmd:                nil,
			stdin:              nil,
			wmu:                sync.Mutex{},
			mu:                 sync.Mutex{},
			nextID:             0,
			wait:               nil,
			events:             nil,
			dead:               nil,
			dmu:                sync.Mutex{},
			opened:             false,
			failed:             false,
			queued:             nil,
			completionTriggers: "",
			signatureTriggers:  "",
			diags:              newDiagnosing(),
		}
		c := &client
		close(c.ready)
		got, err := c.SemanticTokens(context.Background(), "/x.go")
		if got != nil || err != nil {
			t.Fatalf("%v: got %v, %v", p, got, err)
		}
	}
}

// A message whose header cannot be trusted is refused, not read.
func TestReadMessageChecksTheHeader(t *testing.T) {
	read := func(s string) ([]byte, error) { return readMessage(bufio.NewReader(strings.NewReader(s))) }
	if body, err := read("Content-Length: 2\r\n\r\n{}"); err != nil || string(body) != "{}" {
		t.Fatalf("good message: %q, %v", body, err)
	}
	for _, bad := range []string{
		"Content-Length: -1\r\n\r\n",
		"Content-Length: 99999999999\r\n\r\n",
		"Content-Length: x\r\n\r\n",
		"Content-Type: a\r\n\r\n{}",
		"Content-Length: 2" + strings.Repeat(" ", maxHeaderLine) + "\r\n\r\n{}",
	} {
		if _, err := read(bad); err == nil {
			t.Errorf("%.40q: read, want refused", bad)
		}
	}
}

// A server that breaks the framing is stopped, so that a waiting request
// returns instead of waiting for its answer forever.
func TestBrokenFramingStopsTheServer(t *testing.T) {
	server := settings.Server{
		Name:          "broken",
		Command:       "sh",
		Args:          []string{"-c", `printf 'Content-Length: nope\r\n\r\n'; exec sleep 60`},
		Env:           nil,
		Config:        nil,
		Customized:    false,
		CommandChosen: false,
	}
	s := &server
	c, err := Start(s, t.TempDir(), make(chan Event, 16))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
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
		cr, sw := io.Pipe() // server -> client
		sr, cw := io.Pipe() // client -> server
		server := settings.Server{
			Name:          "fake",
			Command:       "fake",
			Args:          nil,
			Env:           nil,
			Config:        nil,
			Customized:    false,
			CommandChosen: false,
		}
		c := Connect(&server, t.TempDir(), cr, cw, make(chan Event, 16))
		methods := make(chan string, 16)
		go func() {
			r := bufio.NewReader(sr)
			for {
				body, err := readMessage(r)
				if err != nil {
					close(methods)
					return
				}
				var m struct {
					ID     *int   `json:"id"`
					Method string `json:"method"`
				}
				if json.Unmarshal(body, &m) != nil {
					continue
				}
				if m.Method == "initialize" && m.ID != nil {
					reply := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"result":{"capabilities":{}}}`, *m.ID)
					fmt.Fprintf(sw, "Content-Length: %d\r\n\r\n%s", len(reply), reply)
					continue
				}
				methods <- m.Method
			}
		}()
		c.DidOpen("/a.go", "go", "old", 1)
		<-c.Ready()
		c.DidChange("/a.go", "new", 2)
		c.DidSave("/a.go")
		c.DidClose("/a.go")
		var got []string
		for len(got) < 5 {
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
		want := []string{"initialized", "textDocument/didOpen", "textDocument/didChange", "textDocument/didSave", "textDocument/didClose"}
		got = slices.DeleteFunc(got, func(m string) bool { return m == "workspace/didChangeConfiguration" })
		if !slices.Equal(got[:len(want)], want) {
			t.Fatalf("order = %v, want %v", got, want)
		}
		cw.Close()
		sw.Close()
	}
}

// A server that fails to initialize gets no queue of documents: what was
// queued is dropped, and later notifications are ignored.
func TestFailedInitializationDropsQueuedDocuments(t *testing.T) {
	cr, sw := io.Pipe()
	sr, cw := io.Pipe()
	server := settings.Server{
		Name:          "fake",
		Command:       "fake",
		Args:          nil,
		Env:           nil,
		Config:        nil,
		Customized:    false,
		CommandChosen: false,
	}
	events := make(chan Event, 16)
	c := Connect(&server, t.TempDir(), cr, cw, events)
	go func() {
		r := bufio.NewReader(sr)
		for {
			body, err := readMessage(r)
			if err != nil {
				return
			}
			var m struct {
				ID     *int   `json:"id"`
				Method string `json:"method"`
			}
			if json.Unmarshal(body, &m) == nil && m.Method == "initialize" && m.ID != nil {
				reply := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"error":{"code":-32603,"message":"boom"}}`, *m.ID)
				fmt.Fprintf(sw, "Content-Length: %d\r\n\r\n%s", len(reply), reply)
			}
		}
	}()
	c.DidOpen("/a.go", "go", "old", 1)
	select {
	case ev := <-events:
		if ev.Err == nil {
			t.Fatalf("event = %+v, want an initialization error", ev)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no initialization error")
	}
	for i := range 100 {
		c.DidChange("/a.go", "text", i+2)
	}
	c.dmu.Lock()
	defer c.dmu.Unlock()
	if !c.failed || len(c.queued) != 0 {
		t.Fatalf("failed = %v, queued = %d; want failed with an empty queue", c.failed, len(c.queued))
	}
	cw.Close()
	sw.Close()
}
