// Package lsp is a minimal Language Server Protocol client.
package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
)

// Position is an LSP position (UTF-16 character offset).
type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// Range is an LSP range.
type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

// Location is an LSP location.
type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

// Diagnostic is an LSP diagnostic.
type Diagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity,omitempty"`
	Message  string `json:"message"`
	Source   string `json:"source,omitempty"`
	// Code and Data are kept verbatim so a code action request can hand the
	// diagnostic back to the server unchanged.
	Code json.RawMessage `json:"code,omitempty"`
	Data json.RawMessage `json:"data,omitempty"`
	// CodeDescription links to a page that explains Code.
	CodeDescription *CodeDescription `json:"codeDescription,omitempty"`
}

// CodeDescription is where a diagnostic's code is explained.
type CodeDescription struct {
	Href string `json:"href"`
}

// CodeString is the diagnostic's code as text: a string or a number. It is
// "" when there is none.
func (d Diagnostic) CodeString() string {
	if len(d.Code) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(d.Code, &s) == nil {
		return s
	}
	var n json.Number
	if json.Unmarshal(d.Code, &n) == nil {
		return n.String()
	}
	return ""
}

// TextEdit is an LSP text edit.
type TextEdit struct {
	Range   Range  `json:"range"`
	NewText string `json:"newText"`
}

// CompletionItem is the subset of an LSP completion item we use.
type CompletionItem struct {
	Label      string    `json:"label"`
	Detail     string    `json:"detail"`
	Kind       int       `json:"kind"`
	InsertText string    `json:"insertText"`
	FilterText string    `json:"filterText"`
	SortText   string    `json:"sortText"`
	TextEdit   *TextEdit `json:"textEdit"`
	// InsertTextFormat 2 means snippet syntax.
	InsertTextFormat int `json:"insertTextFormat"`
}

// WorkspaceEdit maps file URIs to edits.
type WorkspaceEdit map[string][]TextEdit

// Command is an LSP command the server runs via workspace/executeCommand.
type Command struct {
	Title     string            `json:"title"`
	Command   string            `json:"command"`
	Arguments []json.RawMessage `json:"arguments,omitempty"`
}

// CodeAction is an LSP code action (quick fix or refactoring). Raw keeps the
// server's object for codeAction/resolve.
type CodeAction struct {
	Title       string
	Kind        string
	IsPreferred bool
	Edit        WorkspaceEdit
	Command     *Command
	Raw         json.RawMessage
}

// Event is an asynchronous notification from a server.
type Event struct {
	Server      string
	URI         string
	Diagnostics []Diagnostic
	Message     string
	Err         error
	// Edit is set when the server asks the editor to apply a workspace edit
	// (workspace/applyEdit), e.g. while running a code action's command.
	Edit WorkspaceEdit
	// Document is set when the server asks the editor to show a file or web
	// page (window/showDocument).
	Document string
	// Resolved is set when the editor has finished looking for the command of
	// a server (core/tsgo.go); no server sent it.
	Resolved *Resolved
}

// Resolved is the command found for a server whose command is looked for
// off the main loop. Path is "" when none was found. Gen is the manager's
// generation when the search started; an answer of an older one is dropped.
type Resolved struct {
	Server string
	Gen    int
	Path   string
}

type response struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// Client talks to one language server process.
type Client struct {
	Name   string
	Root   string
	server *config.Server

	cmd    *exec.Cmd
	stdin  io.WriteCloser
	wmu    sync.Mutex
	mu     sync.Mutex
	nextID int
	wait   map[int]chan response
	events chan<- Event
	caps   map[string]any
	ready  chan struct{}
	dead   chan struct{}

	// dmu orders the document notifications (didOpen, didChange, didSave,
	// didClose): until the server is initialized they wait in queued, and
	// initialize sends them in the order they were called before it closes
	// ready. After that they go out from the caller, under dmu. When the
	// initialization fails (failed), the queue is dropped and they are ignored.
	dmu    sync.Mutex
	opened bool
	failed bool
	queued []func()

	completionTriggers string
	signatureTriggers  string
}

// Start launches a server and performs the initialize handshake in the
// background. Events (diagnostics, messages) are sent to events.
func Start(s *config.Server, root string, events chan<- Event) (*Client, error) {
	if s.Command == "" {
		return nil, msg.Err("lsp.nocommand", s.Name)
	}
	path, err := exec.LookPath(s.Command)
	if err != nil {
		return nil, msg.Err("acp.notfound", s.Command)
	}
	cmd := exec.Command(path, s.Args...)
	cmd.Dir = root
	cmd.Env = os.Environ()
	for k, v := range s.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	c := newClient(s, root, stdin, events)
	c.cmd = cmd
	go c.readLoop(bufio.NewReader(stdout))
	go func() {
		cmd.Wait()
		close(c.dead)
	}()
	go c.initialize()
	return c, nil
}

// Connect is Start for a server the client did not start: it reads the
// server's messages from r and writes to w (the tests' servers). The server
// is dead once r ends.
func Connect(s *config.Server, root string, r io.Reader, w io.WriteCloser, events chan<- Event) *Client {
	c := newClient(s, root, w, events)
	go func() {
		c.readLoop(bufio.NewReader(r))
		close(c.dead)
	}()
	go c.initialize()
	return c
}

func newClient(s *config.Server, root string, w io.WriteCloser, events chan<- Event) *Client {
	client := Client{
		Name: s.Name, Root: root, server: s, stdin: w,
		wait: map[int]chan response{}, events: events,
		ready: make(chan struct{}), dead: make(chan struct{}),
		dmu:                sync.Mutex{},
		opened:             false,
		failed:             false,
		queued:             nil,
		cmd:                nil,
		wmu:                sync.Mutex{},
		mu:                 sync.Mutex{},
		nextID:             0,
		caps:               nil,
		completionTriggers: "",
		signatureTriggers:  "",
	}
	return &client
}

func (c *Client) initialize() {
	params := map[string]any{
		"processId": os.Getpid(),
		"rootUri":   URI(c.Root),
		"rootPath":  c.Root,
		"workspaceFolders": []map[string]any{
			{"uri": URI(c.Root), "name": filepath.Base(c.Root)},
		},
		"initializationOptions": c.server.Config,
		"capabilities": map[string]any{
			"general": map[string]any{"positionEncodings": []string{"utf-16"}},
			"window":  map[string]any{"showDocument": map[string]any{"support": true}},
			"workspace": map[string]any{
				"configuration":    true,
				"workspaceFolders": true,
				"applyEdit":        true,
				"workspaceEdit":    map[string]any{"documentChanges": true},
				"executeCommand":   map[string]any{},
				"symbol":           map[string]any{},
			},
			"textDocument": map[string]any{
				"synchronization": map[string]any{"didSave": true},
				"hover":           map[string]any{"contentFormat": []string{"markdown", "plaintext"}},
				"completion": map[string]any{
					"completionItem": map[string]any{"snippetSupport": false},
				},
				"signatureHelp": map[string]any{
					"signatureInformation": map[string]any{
						"documentationFormat":    []string{"plaintext"},
						"parameterInformation":   map[string]any{"labelOffsetSupport": true},
						"activeParameterSupport": true,
					},
				},
				"definition": map[string]any{},
				"references": map[string]any{},
				"rename":     map[string]any{},
				"formatting": map[string]any{},
				"documentSymbol": map[string]any{
					"hierarchicalDocumentSymbolSupport": true,
				},
				"codeAction": map[string]any{
					"codeActionLiteralSupport": map[string]any{
						"codeActionKind": map[string]any{"valueSet": []string{
							"", "quickfix", "refactor", "refactor.extract", "refactor.inline",
							"refactor.rewrite", "source", "source.organizeImports", "source.fixAll",
						}},
					},
					"isPreferredSupport": true,
					"dataSupport":        true,
					"resolveSupport":     map[string]any{"properties": []string{"edit"}},
				},
				"publishDiagnostics": map[string]any{},
				"semanticTokens": map[string]any{
					"requests":       map[string]any{"full": true},
					"tokenTypes":     semanticTokenTypes,
					"tokenModifiers": semanticTokenModifiers,
					"formats":        []string{"relative"},
				},
			},
		},
	}
	var res struct {
		Capabilities map[string]any `json:"capabilities"`
	}
	if err := c.Call(context.Background(), "initialize", params, &res); err != nil {
		c.events <- Event{
			Server:      c.Name,
			Err:         msg.Err("lsp.initfail", c.Name, err),
			URI:         "",
			Diagnostics: nil,
			Message:     "",
			Edit:        nil,
			Document:    "",
			Resolved:    nil,
		}
		c.dmu.Lock()
		c.failed = true
		c.queued = nil
		c.dmu.Unlock()
		return
	}
	c.caps = res.Capabilities
	if cp, ok := c.caps["completionProvider"].(map[string]any); ok {
		if tc, ok := cp["triggerCharacters"].([]any); ok {
			for _, t := range tc {
				if s, ok := t.(string); ok {
					c.completionTriggers += s
				}
			}
		}
	}
	if sp, ok := c.caps["signatureHelpProvider"].(map[string]any); ok {
		for _, key := range []string{"triggerCharacters", "retriggerCharacters"} {
			if tc, ok := sp[key].([]any); ok {
				for _, t := range tc {
					if s, ok := t.(string); ok && !strings.Contains(c.signatureTriggers, s) {
						c.signatureTriggers += s
					}
				}
			}
		}
	}
	if c.caps["signatureHelpProvider"] != nil && c.signatureTriggers == "" {
		c.signatureTriggers = "(,"
	}
	c.Notify("initialized", map[string]any{})
	if c.server.Config != nil {
		c.Notify("workspace/didChangeConfiguration", map[string]any{"settings": c.server.Config})
	}
	c.dmu.Lock()
	for _, send := range c.queued {
		send()
	}
	c.queued = nil
	c.opened = true
	close(c.ready)
	c.dmu.Unlock()
}

// document sends a document notification now when the server is initialized,
// or after the ones called before it otherwise.
func (c *Client) document(method string, params map[string]any) {
	c.dmu.Lock()
	defer c.dmu.Unlock()
	if c.failed {
		return
	}
	if !c.opened {
		c.queued = append(c.queued, func() { c.Notify(method, params) })
		return
	}
	c.Notify(method, params)
}

// IsCompletionTrigger reports whether typing r should open completion.
func (c *Client) IsCompletionTrigger(r rune) bool {
	select {
	case <-c.ready:
	default:
		return false
	}
	return strings.ContainsRune(c.completionTriggers, r)
}

// IsSignatureTrigger reports whether typing r should show signature help.
func (c *Client) IsSignatureTrigger(r rune) bool {
	select {
	case <-c.ready:
	default:
		return false
	}
	return strings.ContainsRune(c.signatureTriggers, r)
}

// Supports reports whether the server advertised a capability, e.g.
// "hoverProvider".
func (c *Client) Supports(cap string) bool {
	select {
	case <-c.ready:
	default:
		return false
	}
	v, ok := c.caps[cap]
	if !ok || v == nil {
		return false
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return true
}

// Ready is closed once the server is initialized.
func (c *Client) Ready() <-chan struct{} { return c.ready }

// Stop shuts the server down.
func (c *Client) Stop() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = c.Call(ctx, "shutdown", nil, nil)
	c.Notify("exit", nil)
	select {
	case <-c.dead:
	case <-time.After(time.Second):
		if c.cmd != nil {
			c.cmd.Process.Kill()
		} else {
			c.stdin.Close()
		}
	}
}

func (c *Client) write(msg map[string]any) error {
	msg["jsonrpc"] = "2.0"
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	if _, err := fmt.Fprintf(c.stdin, "Content-Length: %d\r\n\r\n", len(data)); err != nil {
		return err
	}
	_, err = c.stdin.Write(data)
	return err
}

// Notify sends a notification.
func (c *Client) Notify(method string, params any) {
	m := map[string]any{"method": method}
	if params != nil {
		m["params"] = params
	}
	_ = c.write(m)
}

// Call sends a request and decodes the result into out (if non-nil).
func (c *Client) Call(ctx context.Context, method string, params any, out any) error {
	if method != "initialize" && method != "shutdown" {
		select {
		case <-c.ready:
		case <-ctx.Done():
			return ctx.Err()
		case <-c.dead:
			return msg.Err("lsp.exited")
		}
	}
	c.mu.Lock()
	c.nextID++
	id := c.nextID
	ch := make(chan response, 1)
	c.wait[id] = ch
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.wait, id)
		c.mu.Unlock()
	}()
	m := map[string]any{"id": id, "method": method}
	if params != nil {
		m["params"] = params
	}
	if err := c.write(m); err != nil {
		return err
	}
	select {
	case r := <-ch:
		if r.Error != nil {
			return errors.New(r.Error.Message)
		}
		if out != nil && len(r.Result) > 0 {
			return json.Unmarshal(r.Result, out)
		}
		return nil
	case <-ctx.Done():
		c.Notify("$/cancelRequest", map[string]any{"id": id})
		return ctx.Err()
	case <-c.dead:
		return msg.Err("lsp.exited")
	}
}

// maxMessage is the largest message read from a language server. A header
// that asks for more, or that cannot be read, ends the connection.
const maxMessage = 64 << 20

// maxHeaderLine is the longest header line read from a language server.
const maxHeaderLine = 4096

// readMessage reads one message: header lines up to an empty line, then a
// body of Content-Length bytes.
func readMessage(r *bufio.Reader) ([]byte, error) {
	length := -1
	for {
		line, err := readHeaderLine(r)
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if v, ok := strings.CutPrefix(line, "Content-Length:"); ok {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil || n < 0 || n > maxMessage {
				return nil, fmt.Errorf("lsp: bad Content-Length %q", v)
			}
			length = n
		}
	}
	if length < 0 {
		return nil, errors.New("lsp: no Content-Length")
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	return body, nil
}

// readHeaderLine reads a line of at most maxHeaderLine bytes.
func readHeaderLine(r *bufio.Reader) (string, error) {
	var sb strings.Builder
	for {
		part, err := r.ReadSlice('\n')
		if sb.Len()+len(part) > maxHeaderLine {
			return "", errors.New("lsp: header line too long")
		}
		sb.Write(part)
		if err == nil {
			return sb.String(), nil
		}
		if err != bufio.ErrBufferFull {
			return "", err
		}
	}
}

func (c *Client) readLoop(r *bufio.Reader) {
	for {
		body, err := readMessage(r)
		if err != nil {
			// A server that breaks the framing cannot be read any further:
			// stop it, so that waiting requests end (c.dead).
			if c.cmd != nil && c.cmd.Process != nil {
				c.cmd.Process.Kill()
			}
			return
		}
		var msg struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
			response
		}
		if json.Unmarshal(body, &msg) != nil {
			continue
		}
		switch {
		case msg.Method != "" && len(msg.ID) > 0:
			c.handleRequest(msg.ID, msg.Method, msg.Params)
		case msg.Method != "":
			c.handleNotification(msg.Method, msg.Params)
		default:
			id, err := strconv.Atoi(string(msg.ID))
			if err != nil {
				continue
			}
			c.mu.Lock()
			ch := c.wait[id]
			c.mu.Unlock()
			if ch != nil {
				ch <- msg.response
			}
		}
	}
}

func (c *Client) handleRequest(id json.RawMessage, method string, params json.RawMessage) {
	var result any
	if method == "workspace/configuration" {
		var p struct {
			Items []struct {
				Section string `json:"section"`
			} `json:"items"`
		}
		json.Unmarshal(params, &p)
		res := make([]any, len(p.Items))
		for i, it := range p.Items {
			res[i] = lookupSection(c.server.Config, it.Section)
		}
		result = res
	}
	if method == "workspace/applyEdit" {
		var p struct {
			Edit json.RawMessage `json:"edit"`
		}
		json.Unmarshal(params, &p)
		c.events <- Event{
			Server:      c.Name,
			Edit:        parseWorkspaceEdit(p.Edit),
			URI:         "",
			Diagnostics: nil,
			Message:     "",
			Err:         nil,
			Document:    "",
			Resolved:    nil,
		}
		result = map[string]any{"applied": true}
	}
	if method == "window/showDocument" {
		var p struct {
			URI string `json:"uri"`
		}
		json.Unmarshal(params, &p)
		c.events <- Event{
			Server:      c.Name,
			Document:    p.URI,
			URI:         "",
			Diagnostics: nil,
			Message:     "",
			Err:         nil,
			Edit:        nil,
			Resolved:    nil,
		}
		result = map[string]any{"success": true}
	}
	if method == "workspace/workspaceFolders" {
		result = []map[string]any{{"uri": URI(c.Root), "name": filepath.Base(c.Root)}}
	}
	_ = c.write(map[string]any{"id": id, "result": result})
}

func lookupSection(cfg any, section string) any {
	if section == "" {
		return cfg
	}
	cur := cfg
	for part := range strings.SplitSeq(section, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return cur
}

func (c *Client) handleNotification(method string, params json.RawMessage) {
	switch method {
	case "textDocument/publishDiagnostics":
		var p struct {
			URI         string       `json:"uri"`
			Diagnostics []Diagnostic `json:"diagnostics"`
		}
		if json.Unmarshal(params, &p) == nil {
			c.events <- Event{
				Server:      c.Name,
				URI:         p.URI,
				Diagnostics: p.Diagnostics,
				Message:     "",
				Err:         nil,
				Edit:        nil,
				Document:    "",
				Resolved:    nil,
			}
		}
	case "window/showMessage":
		var p struct {
			Type    int    `json:"type"`
			Message string `json:"message"`
		}
		if json.Unmarshal(params, &p) == nil && p.Type <= 2 {
			c.events <- Event{
				Server:      c.Name,
				Message:     p.Message,
				URI:         "",
				Diagnostics: nil,
				Err:         nil,
				Edit:        nil,
				Document:    "",
				Resolved:    nil,
			}
		}
	}
}

// ---- document sync ----

// DidOpen notifies the server about an opened document.
func (c *Client) DidOpen(path, languageID, text string, version int) {
	c.document("textDocument/didOpen", map[string]any{
		"textDocument": map[string]any{"uri": URI(path), "languageId": languageID, "version": version, "text": text},
	})
}

// DidChange sends the full new text of a document.
func (c *Client) DidChange(path, text string, version int) {
	c.document("textDocument/didChange", map[string]any{
		"textDocument":   map[string]any{"uri": URI(path), "version": version},
		"contentChanges": []map[string]any{{"text": text}},
	})
}

// DidSave notifies the server that a document was saved.
func (c *Client) DidSave(path string) {
	c.document("textDocument/didSave", map[string]any{"textDocument": map[string]any{"uri": URI(path)}})
}

// DidClose notifies the server that a document was closed.
func (c *Client) DidClose(path string) {
	c.document("textDocument/didClose", map[string]any{"textDocument": map[string]any{"uri": URI(path)}})
}

// ---- requests ----

func docPos(path string, pos Position) map[string]any {
	return map[string]any{"textDocument": map[string]any{"uri": URI(path)}, "position": pos}
}

// Hover returns hover text at pos.
func (c *Client) Hover(ctx context.Context, path string, pos Position) (string, error) {
	var res struct {
		Contents json.RawMessage `json:"contents"`
	}
	if err := c.Call(ctx, "textDocument/hover", docPos(path, pos), &res); err != nil {
		return "", err
	}
	return hoverText(res.Contents), nil
}

func hoverText(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var mc struct {
		Kind     string `json:"kind"`
		Language string `json:"language"`
		Value    string `json:"value"`
	}
	if json.Unmarshal(raw, &mc) == nil && mc.Value != "" {
		return mc.Value
	}
	var arr []json.RawMessage
	if json.Unmarshal(raw, &arr) == nil {
		var parts []string
		for _, a := range arr {
			if t := hoverText(a); t != "" {
				parts = append(parts, t)
			}
		}
		return strings.Join(parts, "\n\n")
	}
	return ""
}

// Definition returns the definition locations of the symbol at pos.
func (c *Client) Definition(ctx context.Context, path string, pos Position) ([]Location, error) {
	var raw json.RawMessage
	if err := c.Call(ctx, "textDocument/definition", docPos(path, pos), &raw); err != nil {
		return nil, err
	}
	return parseLocations(raw), nil
}

// References returns all references to the symbol at pos.
func (c *Client) References(ctx context.Context, path string, pos Position) ([]Location, error) {
	p := docPos(path, pos)
	p["context"] = map[string]any{"includeDeclaration": true}
	var raw json.RawMessage
	if err := c.Call(ctx, "textDocument/references", p, &raw); err != nil {
		return nil, err
	}
	return parseLocations(raw), nil
}

func parseLocations(raw json.RawMessage) []Location {
	var one Location
	if json.Unmarshal(raw, &one) == nil && one.URI != "" {
		return []Location{one}
	}
	var many []struct {
		Location
		TargetURI            string `json:"targetUri"`
		TargetSelectionRange Range  `json:"targetSelectionRange"`
	}
	json.Unmarshal(raw, &many)
	out := make([]Location, 0, len(many))
	for _, l := range many {
		if l.TargetURI != "" {
			out = append(out, Location{URI: l.TargetURI, Range: l.TargetSelectionRange})
		} else {
			out = append(out, l.Location)
		}
	}
	return out
}

// SignatureHelp is the active signature at a call. The active parameter is
// the rune range [ParamStart, ParamEnd) of Label; both are -1 when unknown.
type SignatureHelp struct {
	Label                string
	ParamStart, ParamEnd int
}

// SignatureHelp returns the signature of the call around pos, or nil.
func (c *Client) SignatureHelp(ctx context.Context, path string, pos Position) (*SignatureHelp, error) {
	var raw json.RawMessage
	if err := c.Call(ctx, "textDocument/signatureHelp", docPos(path, pos), &raw); err != nil {
		return nil, err
	}
	return parseSignatureHelp(raw), nil
}

func parseSignatureHelp(raw json.RawMessage) *SignatureHelp {
	var res struct {
		Signatures []struct {
			Label      string `json:"label"`
			Parameters []struct {
				Label json.RawMessage `json:"label"`
			} `json:"parameters"`
			ActiveParameter *int `json:"activeParameter"`
		} `json:"signatures"`
		ActiveSignature *int `json:"activeSignature"`
		ActiveParameter *int `json:"activeParameter"`
	}
	if json.Unmarshal(raw, &res) != nil || len(res.Signatures) == 0 {
		return nil
	}
	i := 0
	if res.ActiveSignature != nil && *res.ActiveSignature >= 0 && *res.ActiveSignature < len(res.Signatures) {
		i = *res.ActiveSignature
	}
	sig := res.Signatures[i]
	if sig.Label == "" {
		return nil
	}
	signatureHelp := SignatureHelp{Label: sig.Label, ParamStart: -1, ParamEnd: -1}
	out := &signatureHelp
	n := -1
	if sig.ActiveParameter != nil {
		n = *sig.ActiveParameter
	} else if res.ActiveParameter != nil {
		n = *res.ActiveParameter
	}
	if n < 0 || n >= len(sig.Parameters) {
		return out
	}
	label := []rune(sig.Label)
	var span [2]int
	var name string
	switch {
	case json.Unmarshal(sig.Parameters[n].Label, &span) == nil:
		out.ParamStart, out.ParamEnd = FromUTF16(label, span[0]), FromUTF16(label, span[1])
	case json.Unmarshal(sig.Parameters[n].Label, &name) == nil && name != "":
		if at := strings.Index(sig.Label, name); at >= 0 {
			out.ParamStart = len([]rune(sig.Label[:at]))
			out.ParamEnd = out.ParamStart + len([]rune(name))
		}
	}
	return out
}

// Completion returns completion items at pos.
func (c *Client) Completion(ctx context.Context, path string, pos Position) ([]CompletionItem, error) {
	var raw json.RawMessage
	if err := c.Call(ctx, "textDocument/completion", docPos(path, pos), &raw); err != nil {
		return nil, err
	}
	var list struct {
		Items []CompletionItem `json:"items"`
	}
	if json.Unmarshal(raw, &list) == nil && list.Items != nil {
		return list.Items, nil
	}
	var items []CompletionItem
	json.Unmarshal(raw, &items)
	return items, nil
}

// Rename returns the edits needed to rename the symbol at pos.
func (c *Client) Rename(ctx context.Context, path string, pos Position, newName string) (WorkspaceEdit, error) {
	p := docPos(path, pos)
	p["newName"] = newName
	var raw json.RawMessage
	if err := c.Call(ctx, "textDocument/rename", p, &raw); err != nil {
		return nil, err
	}
	return parseWorkspaceEdit(raw), nil
}

// parseWorkspaceEdit reads both the "changes" and the "documentChanges"
// forms. File operations (create, rename, delete) are skipped.
func parseWorkspaceEdit(raw json.RawMessage) WorkspaceEdit {
	var res struct {
		Changes         map[string][]TextEdit `json:"changes"`
		DocumentChanges []struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Edits []TextEdit `json:"edits"`
		} `json:"documentChanges"`
	}
	json.Unmarshal(raw, &res)
	we := WorkspaceEdit{}
	for uri, edits := range res.Changes {
		we[uri] = append(we[uri], edits...)
	}
	for _, dc := range res.DocumentChanges {
		if dc.TextDocument.URI != "" {
			we[dc.TextDocument.URI] = append(we[dc.TextDocument.URI], dc.Edits...)
		}
	}
	return we
}

// CodeActions returns the code actions for rng, given the diagnostics that
// overlap it.
func (c *Client) CodeActions(ctx context.Context, path string, rng Range, diags []Diagnostic) ([]CodeAction, error) {
	if diags == nil {
		diags = []Diagnostic{}
	}
	var raw []json.RawMessage
	err := c.Call(ctx, "textDocument/codeAction", map[string]any{
		"textDocument": map[string]any{"uri": URI(path)},
		"range":        rng,
		"context":      map[string]any{"diagnostics": diags, "triggerKind": 1},
	}, &raw)
	if err != nil {
		return nil, err
	}
	out := make([]CodeAction, 0, len(raw))
	for _, r := range raw {
		if a, ok := parseCodeAction(r); ok {
			out = append(out, a)
		}
	}
	return out, nil
}

// parseCodeAction reads a CodeAction, or a bare Command (whose "command"
// field is a string rather than an object). Disabled actions are dropped.
func parseCodeAction(raw json.RawMessage) (CodeAction, bool) {
	var a struct {
		Title       string          `json:"title"`
		Kind        string          `json:"kind"`
		IsPreferred bool            `json:"isPreferred"`
		Disabled    json.RawMessage `json:"disabled"`
		Edit        json.RawMessage `json:"edit"`
		Command     json.RawMessage `json:"command"`
	}
	if json.Unmarshal(raw, &a) != nil || a.Title == "" || len(a.Disabled) > 0 {
		return CodeAction{
			Title:       "",
			Kind:        "",
			IsPreferred: false,
			Edit:        nil,
			Command:     nil,
			Raw:         nil,
		}, false
	}
	var edit WorkspaceEdit
	if len(a.Edit) > 0 {
		edit = parseWorkspaceEdit(a.Edit)
	}
	var cmd Command
	var command *Command
	var name string
	if json.Unmarshal(a.Command, &name) == nil {
		if json.Unmarshal(raw, &cmd) == nil {
			command = &cmd
		}
	} else if json.Unmarshal(a.Command, &cmd) == nil && cmd.Command != "" {
		command = &cmd
	}
	return CodeAction{
		Title:       a.Title,
		Kind:        a.Kind,
		IsPreferred: a.IsPreferred,
		Raw:         raw,
		Edit:        edit,
		Command:     command,
	}, true
}

// ResolveCodeAction fills in an action's edit via codeAction/resolve when the
// server left it out.
func (c *Client) ResolveCodeAction(ctx context.Context, a CodeAction) (CodeAction, error) {
	if a.Edit != nil || !c.resolvesCodeActions() {
		return a, nil
	}
	var raw json.RawMessage
	if err := c.Call(ctx, "codeAction/resolve", a.Raw, &raw); err != nil {
		return a, err
	}
	if r, ok := parseCodeAction(raw); ok {
		return r, nil
	}
	return a, nil
}

func (c *Client) resolvesCodeActions() bool {
	cp, _ := c.caps["codeActionProvider"].(map[string]any)
	b, _ := cp["resolveProvider"].(bool)
	return b
}

// ExecuteCommand asks the server to run a command. Edits the command makes
// arrive as workspace/applyEdit requests and are reported as Events.
func (c *Client) ExecuteCommand(ctx context.Context, cmd Command) error {
	p := map[string]any{"command": cmd.Command}
	if len(cmd.Arguments) > 0 {
		p["arguments"] = cmd.Arguments
	}
	return c.Call(ctx, "workspace/executeCommand", p, nil)
}

// Format returns formatting edits for a document.
func (c *Client) Format(ctx context.Context, path string, tabSize int, spaces bool) ([]TextEdit, error) {
	var edits []TextEdit
	err := c.Call(ctx, "textDocument/formatting", map[string]any{
		"textDocument": map[string]any{"uri": URI(path)},
		"options":      map[string]any{"tabSize": tabSize, "insertSpaces": spaces},
	}, &edits)
	return edits, err
}

// ---- conversions ----

// URI converts a path into a file:// URI.
func URI(path string) string {
	abs, _ := filepath.Abs(path)
	url2 := url.URL{Scheme: "file", Path: abs}
	return url2.String()
}

// Path converts a file:// URI into a path.
func Path(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return uri
	}
	return u.Path
}

// ToUTF16 converts a rune column into a UTF-16 offset.
func ToUTF16(line []rune, col int) int {
	n := 0
	for i := 0; i < col && i < len(line); i++ {
		n += len(utf16.Encode([]rune{line[i]}))
	}
	return n
}

// FromUTF16 converts a UTF-16 offset into a rune column.
func FromUTF16(line []rune, off int) int {
	n := 0
	for i, r := range line {
		if n >= off {
			return i
		}
		n += len(utf16.Encode([]rune{r}))
	}
	return len(line)
}
