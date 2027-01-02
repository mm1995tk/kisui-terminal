package agentlink

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/ide"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/regular"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// call.go is the connection of Claude Code to the IDE server: what it is told on its own,
// and the tools it calls (ide.Tools).

// Serve attaches the IDE server that the program made, so that the editor can tell a
// Claude Code connected to it what changes.
func (s *State) Serve(server *ide.Server) { s.server = server }

func (s *State) connected() bool { return s.server != nil && s.server.Connected() }

// shownBuf is the text shown in the focused pane, or nil.
func shownBuf(d *desk.State) *buffer.Buffer {
	if t := d.CurText(); t != nil {
		return t.Buf
	}
	return nil
}

// TellSelection tells the connected Claude Code where the cursor and the selection of the
// current file are, when they moved since it was last told.
func (s *State) TellSelection(d *desk.State) {
	if !s.connected() {
		return
	}
	if sel, ok := ide.SelectionOf(shownBuf(d)); ok && s.sel.Observe(sel) {
		s.server.Notify("selection_changed", sel)
	}
}

// Call is a tool call from Claude Code over the IDE connection, which waits at Reply for
// the answer.
type Call struct {
	Tool  string
	Args  json.RawMessage
	Reply chan<- ide.Reply
}

// callArgs is the arguments of every tool.
type callArgs struct {
	URI       string `json:"uri"`
	FilePath  string `json:"filePath"`
	StartText string `json:"startText"`
	EndText   string `json:"endText"`
	OldPath   string `json:"old_file_path"`
	NewPath   string `json:"new_file_path"`
	NewText   string `json:"new_file_contents"`
	TabName   string `json:"tab_name"`
}

func text(t string) ide.Reply { return ide.Reply{Content: []ide.Content{ide.Text(t)}, Err: nil} }

func value(v any) ide.Reply { return ide.Reply{Content: []ide.Content{ide.JSON(v)}, Err: nil} }

func refuse(why msg.Msg) ide.Reply {
	return ide.Reply{Content: nil, Err: errors.New(why.String())}
}

// TakeCall runs a tool. The answer is among the Outcomes, as a Tell; openDiff has none, and
// is answered when the person decides.
func (s *State) TakeCall(d *desk.State, found Diagnoses, c Call) []Outcome {
	tell := func(r ide.Reply, outs ...Outcome) []Outcome {
		return append(outs, Tell{To: c.Reply, Reply: r})
	}
	var args callArgs
	if len(c.Args) > 0 {
		if err := json.Unmarshal(c.Args, &args); err != nil {
			return tell(refuse(msg.T1(dict.Dict.IDEBadArgs, err)))
		}
	}
	switch c.Tool {
	case "getCurrentSelection":
		return tell(s.selection(d, nil))
	case "getLatestSelection":
		return tell(s.selection(d, s.sel.Last()))
	case "getOpenEditors":
		return tell(openEditors(d))
	case "getWorkspaceFolders":
		return tell(value(map[string]any{"success": true, "rootPath": s.root, "folders": []map[string]any{
			{"name": filepath.Base(s.root), "uri": ide.FileURL(s.root), "path": s.root},
		}}))
	case "getDiagnostics":
		return tell(s.diagnostics(found, args.URI))
	case "openFile":
		r, outs := s.openFile(d, args)
		return tell(r, outs...)
	case "checkDocumentDirty":
		p, t := s.fileTab(d, args.FilePath)
		if t == nil {
			return tell(notOpen(p))
		}
		return tell(value(map[string]any{"success": true, "filePath": p, "isDirty": t.Dirty(), "isUntitled": false}))
	case "saveDocument":
		p, t := s.fileTab(d, args.FilePath)
		if t == nil {
			return tell(notOpen(p))
		}
		saved := value(map[string]any{"success": true, "filePath": p, "saved": true})
		if !t.Dirty() {
			return tell(saved)
		}
		return []Outcome{Save{Tab: t, Then: func(err error) []Outcome {
			if err != nil {
				return tell(refuse(msg.T1[fmt.Stringer](dict.Dict.IDECantSave, msg.Of(err))))
			}
			return tell(saved)
		}}}
	case "openDiff":
		if args.NewPath == "" || args.OldPath == "" {
			return tell(refuse(msg.T(dict.Dict.IDENeedPaths)))
		}
		old, _ := regular.ReadFile(s.abs(args.OldPath))
		s.Propose(args.TabName, s.abs(args.NewPath), string(old), args.NewText, c.Reply)
		return nil
	case "closeAllDiffTabs":
		n := s.proposals.Len()
		return tell(text(fmt.Sprintf("CLOSED_%d_DIFF_TABS", n)), s.Decided(s.proposals.CloseAll())...)
	case "close_tab":
		// Claude Code calls close_tab to clean up after a decision too, when
		// the diff is already gone.
		return tell(text("TAB_CLOSED"), s.Decided(s.proposals.CloseNamed(args.TabName))...)
	}
	return tell(refuse(msg.T1(dict.Dict.IDEUnknownTool, c.Tool)))
}

func (s *State) abs(p string) string {
	if !filepath.IsAbs(p) {
		p = filepath.Join(s.root, p)
	}
	return filepath.Clean(p)
}

// file resolves a path or file:// URI argument.
func (s *State) file(arg string) string {
	if strings.HasPrefix(arg, "file://") {
		if u, err := url.Parse(arg); err == nil {
			arg = u.Path
		}
	}
	return s.abs(arg)
}

// fileTab is the file that the argument arg names, and the tab it is open in, nil when it
// is not.
func (s *State) fileTab(d *desk.State, arg string) (string, *desk.Tab) {
	p := s.abs(arg)
	for _, t := range d.All() {
		if t.Kind() == desk.TabText && t.Buf.Path == p {
			return p, t
		}
	}
	return p, nil
}

func notOpen(p string) ide.Reply {
	return value(map[string]any{"success": false, "message": "Document not open: " + p})
}

// selection is the selection of the current file, or last (nil: none) when no file with a
// name is shown.
func (s *State) selection(d *desk.State, last *ide.Selection) ide.Reply {
	sel, ok := ide.SelectionOf(shownBuf(d))
	switch {
	case ok:
	case last != nil:
		sel = *last
	default:
		return value(map[string]any{"success": false, "message": "No active editor found"})
	}
	return value(map[string]any{"success": true, "text": sel.Text, "filePath": sel.FilePath,
		"fileUrl": sel.FileURL, "selection": sel.Selection})
}

func openEditors(d *desk.State) ide.Reply {
	tabs := []map[string]any{}
	for _, t := range d.All() {
		if t.Kind() != desk.TabText || t.Buf.Path == "" {
			continue
		}
		lang := ""
		if t.Lang() != nil {
			lang = t.Lang().ID()
		}
		tabs = append(tabs, map[string]any{
			"uri": ide.FileURL(t.Buf.Path), "isActive": t == d.CurTab(), "label": filepath.Base(t.Buf.Path),
			"languageId": lang, "isDirty": t.Dirty(),
		})
	}
	return value(map[string]any{"tabs": tabs})
}

var severities = map[lspdata.Severity]string{
	lspdata.SeverityError: "Error", lspdata.SeverityWarning: "Warning",
	lspdata.SeverityInfo: "Information", lspdata.SeverityHint: "Hint",
}

// diagnostics is what was found in the file uri names, "" for every file.
func (s *State) diagnostics(found Diagnoses, uri string) ide.Reply {
	var paths []string
	if uri != "" {
		paths = []string{s.file(uri)}
	} else {
		paths = found.Diagnosed()
	}
	out := []map[string]any{}
	for _, p := range paths {
		ds := []map[string]any{}
		for _, d := range found.Diagnostics(p) {
			ds = append(ds, map[string]any{
				"message": d.Message, "severity": severities[lspdata.SeverityOf(d.Severity)], "source": d.Source,
				"range": map[string]any{
					"start": ide.Pos{Line: d.Range.Start.Line, Character: d.Range.Start.Character},
					"end":   ide.Pos{Line: d.Range.End.Line, Character: d.Range.End.Character},
				},
			})
		}
		if len(ds) > 0 || uri != "" {
			out = append(out, map[string]any{"uri": ide.FileURL(p), "diagnostics": ds})
		}
	}
	return value(out)
}

// openFile shows a file, with the text that args name selected.
func (s *State) openFile(d *desk.State, args callArgs) (ide.Reply, []Outcome) {
	if args.FilePath == "" {
		return refuse(msg.T(dict.Dict.IDENoFilePath)), nil
	}
	p := s.abs(args.FilePath)
	if _, err := os.Stat(p); err != nil {
		return refuse(msg.T1(dict.Dict.IDENoFile, p)), nil
	}
	opened, ok := d.Open(p)
	outs := []Outcome{InDesk{Outs: opened}}
	if !ok {
		return refuse(msg.T1(dict.Dict.IDECantOpen, p)), outs
	}
	d.Follow()
	if b := shownBuf(d); b != nil && args.StartText != "" {
		ide.SelectText(b, args.StartText, args.EndText)
	}
	return text("Opened file: " + p), outs
}
