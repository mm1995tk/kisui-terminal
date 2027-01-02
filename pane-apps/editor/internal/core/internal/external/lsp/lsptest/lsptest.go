// Package lsptest stands in for a language server in tests: an lsp.Client whose
// requests a function answers. Only test files import it.
package lsptest

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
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
		go serve(fromClient, toClient, capabilities, answer)
		return lsp.Connect(s, root, fromServer, toServer, events), nil
	}
}

// relayEnv tells the program of a test that it was started as a server of Command: it is the
// socket of the test.
const relayEnv = "SHJ_TEST_LANGUAGE_SERVER"

// Command is the server name of the settings, for a test that cannot put a server of Start in
// the place of the real one. What the editor starts is the program of the tests, which passes
// on between it and a server of capabilities and answer in the test (Relay, which TestMain of
// the package calls).
func Command(t *testing.T, name string, capabilities map[string]any, answer Answer) *settings.Server {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp("", "ls") // short: the path of a socket has a limit
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	socket := filepath.Join(dir, "s")
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go serve(c, c, capabilities, answer)
		}
	}()
	s := settings.Server{
		Name: name, Command: self, Args: nil, Env: map[string]string{relayEnv: socket}, Config: nil, Customized: true, CommandChosen: true,
	}
	return &s
}

// Relay runs the program as a server of Command when it was started as one, and ends it.
func Relay() {
	socket := os.Getenv(relayEnv)
	if socket == "" {
		return
	}
	c, err := net.Dial("unix", socket)
	if err != nil {
		os.Exit(1)
	}
	go func() {
		io.Copy(c, os.Stdin)
		os.Exit(0) // the editor is gone
	}()
	io.Copy(os.Stdout, c)
	os.Exit(0)
}

// serve says that it has capabilities, and answers every other request that comes from r with
// answer, until the client says exit.
func serve(r io.Reader, w io.WriteCloser, capabilities map[string]any, answer Answer) {
	defer w.Close()
	result := func(method string, params json.RawMessage) any {
		switch method {
		case "initialize":
			return map[string]any{"capabilities": capabilities}
		case "shutdown":
			return nil
		}
		return answer(method, params)
	}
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
		out, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": result(m.Method, m.Params)})
		if err != nil {
			return
		}
		fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(out), out)
	}
}
