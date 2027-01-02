// Package lspdata is the values the language servers and the editor speak of
// (the Language Server Protocol's positions, diagnostics, completion items,
// edits), without the connection they come over: external/lsp reads them from the
// servers and feature/lspui shows them.
package lspdata

import (
	"encoding/json"
	"net/url"
	"path/filepath"
	"unicode/utf16"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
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

// Severity is how serious a diagnostic is, with the numbers of LSP.
type Severity int

const (
	SeverityError Severity = iota + 1
	SeverityWarning
	SeverityInfo
	SeverityHint
)

// SeverityOf is the severity sev of a diagnostic: one without any (0) is an
// error.
func SeverityOf(sev int) Severity {
	if sev == 0 {
		return SeverityError
	}
	return Severity(sev)
}

// DiagStyle is the name of the color of a diagnostic of severity sev.
func DiagStyle(sev Severity) style.Style {
	switch sev {
	case SeverityWarning:
		return style.StyleDiagWarn
	case SeverityInfo:
		return style.StyleDiagInfo
	case SeverityHint:
		return style.StyleDiagHint
	case SeverityError:
		// handled after the switch
	}
	return style.StyleDiagError
}

// SeverityName is the name of the severity sev of a diagnostic, as a message: a
// diagnostic without one (0) is an error. It is empty for a number LSP does not
// have.
func SeverityName(sev int) msg.Msg {
	switch sev {
	case 0, 1:
		return msg.T(dict.Dict.SeverityError)
	case 2:
		return msg.T(dict.Dict.SeverityWarning)
	case 3:
		return msg.T(dict.Dict.SeverityInfo)
	case 4:
		return msg.T(dict.Dict.SeverityHint)
	}
	return msg.S("")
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

// SignatureHelp is the active signature at a call. The active parameter is
// the rune range [ParamStart, ParamEnd) of Label; both are -1 when unknown.
type SignatureHelp struct {
	Label                string
	ParamStart, ParamEnd int
}

// SemanticToken is one token from textDocument/semanticTokens/full, resolved
// to an absolute position and to names from the server's legend.
//
// Line is 0-based. StartChar and Length are in UTF-16 code units, the unit the
// client declares in positionEncodings, so they match Position.Character.
type SemanticToken struct {
	Line      int
	StartChar int
	Length    int
	Type      string   // e.g. "function", "type"; "" if the index is out of the legend
	Modifiers []string // e.g. "declaration", "readonly"
}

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
