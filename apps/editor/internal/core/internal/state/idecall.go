package state

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/proposal"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/regular"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// ideLink is the editor's side of the Claude Code IDE integration: the server
// cmd made, the selection last reported, and the calls that wait for the user's
// decision on a proposal.
type ideLink struct {
	server *ide.Server
	sel    ide.SelectionTracker
	asked  map[proposal.ID]chan<- ide.Reply // who gets the answer to each proposal waiting (State.proposals)
}

// SetServer attaches the MCP server cmd made for the program, so the
// editor can push events.
func (il *ideLink) SetServer(s *ide.Server) { il.server = s }

// IDEEnvKeys are the environment variables that point a Claude Code at the
// IDE server; a terminal started for a shell clears them.
func IDEEnvKeys() []string {
	return []string{ide.EnvPort, ide.EnvEnable, ide.EnvForceTerminal}
}

// StartIDE starts the IDE server for the workspace folder root with the tools
// of ide.Tools, answering through h.
func StartIDE(root string, h func(ctx context.Context, tool string, args json.RawMessage) ([]ide.Content, error)) (*ide.Server, error) {
	return ide.Start(root, ide.Tools(), h)
}

// SetIDEEnv makes a Claude Code started from this process connect to the IDE
// server on port.
func SetIDEEnv(port int) {
	os.Setenv(ide.EnvPort, strconv.Itoa(port))
	os.Setenv(ide.EnvEnable, "true")
	os.Setenv(ide.EnvForceTerminal, "true")
}

// ReachEnv is the environment ("NAME=value") that lets the programs of a
// terminal beside the editor reach it: the IDE server and the control socket
// of this process, as far as it has them.
func ReachEnv() []string {
	var env []string
	for _, k := range append([]string{ctl.EnvSocket}, IDEEnvKeys()...) {
		if v := os.Getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}
	return env
}

func (a *State) ideAbs(p string) string {
	if !filepath.IsAbs(p) {
		p = filepath.Join(a.root, p)
	}
	return filepath.Clean(p)
}

// ideFile resolves a path or file:// URI argument.
func (a *State) ideFile(s string) string {
	if strings.HasPrefix(s, "file://") {
		if u, err := url.Parse(s); err == nil {
			s = u.Path
		}
	}
	return a.ideAbs(s)
}

// currentSelection describes the active text tab's selection; ok is false
// when no named file is open.
func (a *State) currentSelection() (ide.Selection, bool) {
	t := a.CurText()
	if t == nil {
		return ide.Selection{
			Text:      "",
			FilePath:  "",
			FileURL:   "",
			Selection: ide.Range{Start: ide.Pos{Line: 0, Character: 0}, End: ide.Pos{Line: 0, Character: 0}, IsEmpty: false},
		}, false
	}
	return ide.SelectionOf(t.Buf)
}

// NotifySelection pushes selection_changed when the cursor or selection of
// the active file moved since the last push.
func (a *State) NotifySelection() {
	if a.out.ide.server == nil || !a.out.ide.server.Connected() {
		return
	}
	sel, ok := a.currentSelection()
	if !ok {
		return
	}
	if a.out.ide.sel.Observe(sel) {
		a.out.ide.server.Notify("selection_changed", sel)
	}
}

// mentionContext tells the connected agent about the current selection (or
// cursor line) so it can refer to it; it returns false when no agent is
// connected.
func (a *State) mentionContext() bool {
	if a.out.ide.server == nil || !a.out.ide.server.Connected() {
		return false
	}
	sel, ok := a.currentSelection()
	if !ok {
		return false
	}
	start, end := sel.MentionRange()
	a.out.ide.server.Notify("at_mentioned", map[string]any{
		"filePath":  sel.FilePath,
		"lineStart": start,
		"lineEnd":   end,
	})
	a.status.Info(msg.T1(dict.Dict.IDESent, a.Rel(sel.FilePath)))
	return true
}

func (a *State) tabFor(path string) *desk.Tab {
	for _, t := range a.desk.All() {
		if t.Kind() == desk.TabText && t.Buf.Path == path {
			return t
		}
	}
	return nil
}

var lspSeverity = map[lspdata.Severity]string{
	lspdata.SeverityError: "Error", lspdata.SeverityWarning: "Warning",
	lspdata.SeverityInfo: "Information", lspdata.SeverityHint: "Hint",
}

// handleIDE runs an IDE tool call. An answer that is ready goes out as a
// ReplyIDE Effect; openDiff keeps the channel (ideLink.asked) and answers
// when the user decides.
func (a *State) handleIDE(m IDECall) []Effect {
	res, cmd, pending := a.ideCall(m)
	var effs []Effect
	if !pending {
		effs = append(effs, ReplyIDE{To: m.Reply, Reply: res})
	}
	return append(effs, cmd...)
}

// ideCall runs a tool. pending is true when the reply is deferred.
func (a *State) ideCall(m IDECall) (res ide.Reply, cmd []Effect, pending bool) {
	ok := func(v any) (ide.Reply, []Effect, bool) {
		return ide.Reply{Content: []ide.Content{ide.JSON(v)}, Err: nil}, nil, false
	}
	fail := func(why msg.Msg) (ide.Reply, []Effect, bool) {
		return ide.Reply{Err: errors.New(why.String()), Content: nil}, nil, false
	}
	var args struct {
		URI       string `json:"uri"`
		FilePath  string `json:"filePath"`
		StartText string `json:"startText"`
		EndText   string `json:"endText"`
		OldPath   string `json:"old_file_path"`
		NewPath   string `json:"new_file_path"`
		NewText   string `json:"new_file_contents"`
		TabName   string `json:"tab_name"`
	}
	if len(m.Args) > 0 {
		if err := json.Unmarshal(m.Args, &args); err != nil {
			return fail(msg.T1(dict.Dict.IDEBadArgs, err))
		}
	}
	switch m.Tool {
	case "getCurrentSelection", "getLatestSelection":
		if sel, found := a.currentSelection(); found {
			return ok(map[string]any{"success": true, "text": sel.Text, "filePath": sel.FilePath,
				"fileUrl": sel.FileURL, "selection": sel.Selection})
		}
		if last := a.out.ide.sel.Last(); m.Tool == "getLatestSelection" && last != nil {
			return ok(map[string]any{"success": true, "text": last.Text, "filePath": last.FilePath,
				"fileUrl": last.FileURL, "selection": last.Selection})
		}
		return ok(map[string]any{"success": false, "message": "No active editor found"})
	case "getOpenEditors":
		tabs := []map[string]any{}
		for _, t := range a.desk.All() {
			if t.Kind() != desk.TabText || t.Buf.Path == "" {
				continue
			}
			lang := ""
			if t.Lang() != nil {
				lang = t.Lang().ID()
			}
			tabs = append(tabs, map[string]any{
				"uri": ide.FileURL(t.Buf.Path), "isActive": t == a.desk.CurTab(), "label": filepath.Base(t.Buf.Path),
				"languageId": lang, "isDirty": t.Dirty(),
			})
		}
		return ok(map[string]any{"tabs": tabs})
	case "getWorkspaceFolders":
		return ok(map[string]any{"success": true, "rootPath": a.root, "folders": []map[string]any{
			{"name": filepath.Base(a.root), "uri": ide.FileURL(a.root), "path": a.root},
		}})
	case "getDiagnostics":
		var paths []string
		if args.URI != "" {
			paths = []string{a.ideFile(args.URI)}
		} else {
			for p := range a.out.lsp.Diags {
				paths = append(paths, p)
			}
			slices.Sort(paths)
		}
		out := []map[string]any{}
		for _, p := range paths {
			ds := []map[string]any{}
			for _, d := range a.out.lsp.Diagnostics(p) {
				ds = append(ds, map[string]any{
					"message": d.Message, "severity": lspSeverity[lspdata.SeverityOf(d.Severity)], "source": d.Source,
					"range": map[string]any{
						"start": ide.Pos{Line: d.Range.Start.Line, Character: d.Range.Start.Character},
						"end":   ide.Pos{Line: d.Range.End.Line, Character: d.Range.End.Character},
					},
				})
			}
			if len(ds) > 0 || args.URI != "" {
				out = append(out, map[string]any{"uri": ide.FileURL(p), "diagnostics": ds})
			}
		}
		return ok(out)
	case "openFile":
		if args.FilePath == "" {
			return fail(msg.T(dict.Dict.IDENoFilePath))
		}
		p := a.ideAbs(args.FilePath)
		if _, err := os.Stat(p); err != nil {
			return fail(msg.T1(dict.Dict.IDENoFile, p))
		}
		if !a.OpenFile(p) {
			return fail(msg.T1(dict.Dict.IDECantOpen, p))
		}
		a.desk.Follow()
		if t := a.CurText(); t != nil && args.StartText != "" {
			ide.SelectText(t.Buf, args.StartText, args.EndText)
		}
		return ide.Reply{Content: []ide.Content{ide.Text("Opened file: " + p)}, Err: nil}, nil, false
	case "checkDocumentDirty":
		p := a.ideAbs(args.FilePath)
		t := a.tabFor(p)
		if t == nil {
			return ok(map[string]any{"success": false, "message": "Document not open: " + p})
		}
		return ok(map[string]any{"success": true, "filePath": p, "isDirty": t.Dirty(), "isUntitled": false})
	case "saveDocument":
		p := a.ideAbs(args.FilePath)
		t := a.tabFor(p)
		if t == nil {
			return ok(map[string]any{"success": false, "message": "Document not open: " + p})
		}
		if t.Dirty() {
			effs, err := a.saveTab(t)
			if err != nil {
				return fail(msg.T1[fmt.Stringer](dict.Dict.IDECantSave, msg.Of(err)))
			}
			cmd = effs
		}
		return ide.Reply{Content: []ide.Content{ide.JSON(map[string]any{"success": true, "filePath": p, "saved": true})}, Err: nil}, cmd, false
	case "openDiff":
		if args.NewPath == "" || args.OldPath == "" {
			return fail(msg.T(dict.Dict.IDENeedPaths))
		}
		oldPath, newPath := a.ideAbs(args.OldPath), a.ideAbs(args.NewPath)
		old, _ := regular.ReadFile(oldPath)
		a.propose(args.TabName, newPath, string(old), args.NewText, m.Reply)
		return ide.Reply{Content: nil, Err: nil}, nil, true
	case "closeAllDiffTabs":
		n := a.proposals.Len()
		a.decided(a.proposals.CloseAll())
		return ide.Reply{Content: []ide.Content{ide.Text(fmt.Sprintf("CLOSED_%d_DIFF_TABS", n))}, Err: nil}, nil, false
	case "close_tab":
		// Claude Code calls close_tab to clean up after a decision too, when
		// the diff is already gone.
		a.decided(a.proposals.CloseNamed(args.TabName))
		return ide.Reply{Content: []ide.Content{ide.Text("TAB_CLOSED")}, Err: nil}, nil, false
	}
	return fail(msg.T1(dict.Dict.IDEUnknownTool, m.Tool))
}

// IDEHandler adapts the MCP server to a running program: each call is
// delivered to the core as an IDECall through send (the program's own way of
// handing it a message: tea.Program.Send for the TUI) and the reply is
// awaited. Most calls are answered at once; OpenDiff is answered when the user
// decides. IDE integration does not depend on the UI, so it lives here.
func IDEHandler(send func(msg any)) ide.Handler {
	return func(ctx context.Context, tool string, args json.RawMessage) ([]ide.Content, error) {
		reply := make(chan ide.Reply, 1)
		send(IDECall{Tool: tool, Args: args, Reply: reply})
		select {
		case r := <-reply:
			return r.Content, r.Err
		case <-ctx.Done():
			send(IDECancel{Reply: reply})
			return nil, ctx.Err()
		}
	}
}
