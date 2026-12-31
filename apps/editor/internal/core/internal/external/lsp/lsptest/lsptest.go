// Package lsptest stands in for a language server in tests: an lsp.Client whose
// requests a function answers. Only test files import it.
package lsptest

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/textproto"
	"strconv"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
)

// Answer gives the result of a request, a value to write as JSON.
type Answer func(method string, params json.RawMessage) any

// Start starts, in place of lsp.Start, a server that says it has capabilities
// and answers every other request with answer. It is called on a goroutine of
// the server, one request at a time.
func Start(capabilities map[string]any, answer Answer) func(*settings.Server, string, chan<- lsp.Event) (*lsp.Client, error) {
	return func(s *settings.Server, root string, events chan<- lsp.Event) (*lsp.Client, error) {
		fromServer, toClient := io.Pipe()
		fromClient, toServer := io.Pipe()
		go serve(fromClient, toClient, func(method string, params json.RawMessage) any {
			switch method {
			case "initialize":
				return map[string]any{"capabilities": capabilities}
			case "shutdown":
				return nil
			}
			return answer(method, params)
		})
		return lsp.Connect(s, root, fromServer, toServer, events), nil
	}
}

// serve answers the requests that come from r until the client says exit.
func serve(r io.Reader, w io.WriteCloser, answer Answer) {
	defer w.Close()
	br := bufio.NewReader(r)
	for {
		head, err := textproto.NewReader(br).ReadMIMEHeader()
		if err != nil {
			return
		}
		n, err := strconv.Atoi(head.Get("Content-Length"))
		if err != nil {
			return
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(br, body); err != nil {
			return
		}
		var m struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if json.Unmarshal(body, &m) != nil || m.Method == "exit" {
			return
		}
		if m.ID == nil {
			continue // a notification
		}
		out, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": answer(m.Method, m.Params)})
		if err != nil {
			return
		}
		fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(out), out)
	}
}
