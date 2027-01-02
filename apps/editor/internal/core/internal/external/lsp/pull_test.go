package lsp_test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/textproto"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
)

// pullServer is a server that is asked for diagnostics. It answers with one, whose
// message is what answer gives.
type pullServer struct {
	t      *testing.T
	client *lsp.Client
	events chan lsp.Event
	w      io.Writer
	wmu    sync.Mutex
}

// startPull starts a server with capabilities. answer gives the "result" or "error" member
// that answers the n-th request (from 1) for the diagnostics of uri, whose text is text now.
func startPull(t *testing.T, capabilities string, answer func(n int, uri, text string) string) *pullServer {
	t.Helper()
	cr, sw := io.Pipe()
	sr, cw := io.Pipe()
	t.Cleanup(func() { cw.Close(); sw.Close() })
	server := settings.Server{
		Name: "fake", Command: "fake", Args: nil, Env: nil, Config: nil,
		Customized: false, CommandChosen: false,
	}
	s := &pullServer{t: t, client: nil, events: make(chan lsp.Event, 16), w: sw, wmu: sync.Mutex{}}
	go func() {
		r, texts, asked := bufio.NewReader(sr), map[string]string{}, 0
		for {
			body, err := received(r)
			if err != nil {
				return
			}
			var m struct {
				ID     *int   `json:"id"`
				Method string `json:"method"`
				Params struct {
					TextDocument struct {
						URI  string `json:"uri"`
						Text string `json:"text"`
					} `json:"textDocument"`
					ContentChanges []struct {
						Text string `json:"text"`
					} `json:"contentChanges"`
				} `json:"params"`
			}
			if json.Unmarshal(body, &m) != nil {
				continue
			}
			doc := m.Params.TextDocument
			switch m.Method {
			case "initialize":
				s.send(fmt.Sprintf(`"id":%d,"result":{"capabilities":%s}`, *m.ID, capabilities))
			case "textDocument/didOpen":
				texts[doc.URI] = doc.Text
			case "textDocument/didChange":
				texts[doc.URI] = m.Params.ContentChanges[0].Text
			case "textDocument/diagnostic":
				asked++
				s.send(fmt.Sprintf(`"id":%d,%s`, *m.ID, answer(asked, doc.URI, texts[doc.URI])))
			}
		}
	}()
	s.client = lsp.Connect(&server, t.TempDir(), cr, cw, s.events)
	return s
}

// received reads the next message of the client.
func received(r *bufio.Reader) ([]byte, error) {
	head, err := textproto.NewReader(r).ReadMIMEHeader()
	if err != nil {
		return nil, err
	}
	n, err := strconv.Atoi(head.Get("Content-Length"))
	if err != nil {
		return nil, err
	}
	body := make([]byte, n)
	_, err = io.ReadFull(r, body)
	return body, err
}

func (s *pullServer) send(members string) {
	s.wmu.Lock()
	defer s.wmu.Unlock()
	out := `{"jsonrpc":"2.0",` + members + `}`
	fmt.Fprintf(s.w, "Content-Length: %d\r\n\r\n%s", len(out), out)
}

// wants waits for an event that says path has the diagnostics messages.
func (s *pullServer) wants(path string, messages ...string) {
	s.t.Helper()
	var last []string
	timeout := time.After(5 * time.Second)
	for {
		select {
		case ev := <-s.events:
			if lspdata.Path(ev.URI) != path {
				continue
			}
			last = nil
			for _, d := range ev.Diagnostics {
				last = append(last, d.Message)
			}
			if slices.Equal(last, messages) {
				return
			}
		case <-timeout:
			s.t.Fatalf("%s has %q, want %q", path, last, messages)
		}
	}
}

// full is the answer with one diagnostic of each of messages.
func full(messages ...string) string {
	items := make([]lspdata.Diagnostic, 0, len(messages))
	for _, m := range messages {
		items = append(items, diagnosticOf(m))
	}
	out, _ := json.Marshal(items)
	return fmt.Sprintf(`"result":{"kind":"full","items":%s}`, out)
}

func diagnosticOf(message string) lspdata.Diagnostic {
	at := lspdata.Position{Line: 0, Character: 0}
	return lspdata.Diagnostic{
		Range: lspdata.Range{Start: at, End: at}, Severity: 1, Message: message,
		Source: "", Code: nil, Data: nil, CodeDescription: nil,
	}
}

const pullProvider = `{"diagnosticProvider":{"interFileDependencies":true,"workspaceDiagnostics":false}}`

func TestDiagnosticsAreAskedFor(t *testing.T) {
	s := startPull(t, pullProvider, func(_ int, _, text string) string {
		if text == "" {
			return full()
		}
		return full("bad " + text)
	})
	s.client.DidOpen("/a.ts", "typescript", "one", 1) // before the server is ready
	s.wants("/a.ts", "bad one")
	s.client.DidOpen("/b.ts", "typescript", "b", 1)
	s.wants("/b.ts", "bad b")
	s.client.DidChange("/a.ts", "two", 2)
	s.wants("/a.ts", "bad two")
	s.wants("/b.ts", "bad b") // a change asks again for every open document
	s.client.DidChange("/a.ts", "", 3)
	s.wants("/a.ts")
	s.client.DidClose("/b.ts")
	s.wants("/b.ts")
}

// A server that gives some diagnostics when asked and sends others by itself: neither
// takes the place of the other.
func TestPushedDiagnosticsStayBesideTheAskedOnes(t *testing.T) {
	s := startPull(t, pullProvider, func(_ int, _, text string) string { return full(text) })
	s.client.DidOpen("/a.rs", "rust", "own", 1)
	s.wants("/a.rs", "own")
	push := func(items ...lspdata.Diagnostic) {
		out, _ := json.Marshal(map[string]any{"uri": "file:///a.rs", "diagnostics": items})
		s.send(`"method":"textDocument/publishDiagnostics","params":` + string(out))
	}
	push(diagnosticOf("check"))
	s.wants("/a.rs", "check", "own")
	s.client.DidChange("/a.rs", "new", 2)
	s.wants("/a.rs", "check", "new")
	push()
	s.wants("/a.rs", "new")
}

func TestDiagnosticsAreAskedForAgain(t *testing.T) {
	s := startPull(t, pullProvider, func(n int, _, _ string) string {
		switch n {
		case 1: // the server is not ready to answer
			return `"error":{"code":-32802,"message":"cancelled","data":{"retriggerRequest":true}}`
		case 2:
			return full("first")
		}
		return full("second")
	})
	s.client.DidOpen("/a.ts", "typescript", "x", 1)
	s.wants("/a.ts", "first")
	s.send(`"id":1,"method":"workspace/diagnostic/refresh"`)
	s.wants("/a.ts", "second")
}

func TestDiagnosticsAreNotAskedOfAServerThatSendsThem(t *testing.T) {
	asked := make(chan struct{}, 1)
	s := startPull(t, `{"hoverProvider":true}`, func(int, string, string) string {
		asked <- struct{}{}
		return full()
	})
	s.client.DidOpen("/a.go", "go", "x", 1)
	select {
	case <-asked:
		t.Error("the server was asked for diagnostics")
	case <-time.After(600 * time.Millisecond): // three times what a change waits
	}
}
