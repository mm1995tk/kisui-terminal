package core

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

type tabKind int

const (
	TabText tabKind = iota
	TabImage
)

// tabLSP is how a tab is open on the language servers: the servers, chosen
// when it was opened (attachLSP) from Lang.Servers and kept until
// :lsp-restart, so that :config-reload does not move an open tab to another
// server, and the version of the buffer they last got.
type tabLSP struct {
	version int
	servers []serverSlot
}

// headView is the file as the commit rev has it, read-only, shown in place of
// the tab while diff mode shows HEAD on the right (diffhead.go).
type headView struct {
	tab *Tab
	rev string
}

// Tab is one item in the editor area: a text buffer or an image preview.
type Tab struct {
	Kind tabKind

	Buf      *buffer.Buffer
	Hl       *highlighter
	Lang     *config.Language
	AutoVer  int  // buffer version an auto-save timer was last scheduled for
	conflict bool // changed on disk while holding unsaved edits (already reported)

	lspOn tabLSP // the language servers the tab is open on

	// a transient tab (VS Code: preview) gives way to the next one until kept
	Transient    bool
	transientVer int // buffer version when opened; an edit keeps the tab

	Img *ImageView
	Dv  *DiffView // set while the tab is shown as a diff (diff mode)

	head headView // the file as HEAD has it, while diff mode shows HEAD on the right (diffhead.go)

	// set on the read-only tab that holds the base of the diff of the tab it
	// names (DiffView.Left, diffleft.go)
	leftOf *Tab

	Md MdPreview // the Markdown preview beside the buffer (preview.go)
}

// NewImageTab is a tab that shows the image v.
func NewImageTab(v *ImageView) *Tab {
	tab2 := Tab{
		Kind:         TabImage,
		Img:          v,
		Buf:          nil,
		Hl:           nil,
		Lang:         nil,
		AutoVer:      0,
		conflict:     false,
		lspOn:        tabLSP{version: 0, servers: nil},
		Transient:    false,
		transientVer: 0,
		Dv:           nil,
		head:         headView{tab: nil, rev: ""},
		leftOf:       nil,
		Md: MdPreview{
			Mode:        0,
			cache:       nil,
			W:           0,
			ver:         0,
			gen:         0,
			Top:         0,
			cur:         buffer.Pos{Row: 0, Col: 0},
			detailsOpen: nil,
			scanned:     false,
			scanVer:     0,
			scanBlocks:  nil,
			scanImages:  nil,
		},
	}
	return &tab2
}

// NewTab is a text tab holding b.
func NewTab(b *buffer.Buffer) *Tab {
	tab2 := Tab{
		Kind:         TabText,
		Buf:          b,
		Hl:           NewHighlighter(b.Path),
		lspOn:        tabLSP{version: -1, servers: nil},
		Lang:         nil,
		AutoVer:      0,
		conflict:     false,
		Transient:    false,
		transientVer: 0,
		Img:          nil,
		Dv:           nil,
		head:         headView{tab: nil, rev: ""},
		leftOf:       nil,
		Md: MdPreview{
			Mode:        0,
			cache:       nil,
			W:           0,
			ver:         0,
			gen:         0,
			Top:         0,
			cur:         buffer.Pos{Row: 0, Col: 0},
			detailsOpen: nil,
			scanned:     false,
			scanVer:     0,
			scanBlocks:  nil,
			scanImages:  nil,
		},
	}
	return &tab2
}

// Title is the name the tab bar shows for t.
func (t *Tab) Title() string {
	switch t.Kind {
	case TabImage:
		return cells.Visible(t.Img.Name())
	case TabText:
		// handled after the switch
	}
	return cells.Visible(t.Buf.Name())
}

func (t *Tab) dirty() bool { return t.Kind == TabText && t.Buf.Dirty }

// Path is the file t shows, or "" when it has none.
func (t *Tab) Path() string {
	switch t.Kind {
	case TabText:
		return t.Buf.Path
	case TabImage:
		return t.Img.Path
	}
	return ""
}

// GutterWidthFor is the width of the line numbers column for a file of total
// lines: a mark cell (diagnostic or diff sign), the number, and one space.
func GutterWidthFor(total int) int { return len(fmt.Sprint(total)) + 2 }

// GutterWidth is the width of the line number gutter for b.
func GutterWidth(b *buffer.Buffer) int { return GutterWidthFor(len(b.Lines)) }

// EnsureCursorVisible adjusts scrolling so the cursor is on screen.
func EnsureCursorVisible(b *buffer.Buffer, w, h int) {
	if h <= 0 {
		return
	}
	textW := max(1, w-GutterWidth(b))
	margin := min(3, (h-1)/2)
	if b.Cur.Row < b.ScrollRow+margin {
		b.ScrollRow = max(0, b.Cur.Row-margin)
	}
	if b.Cur.Row >= b.ScrollRow+h-margin {
		b.ScrollRow = b.Cur.Row - h + margin + 1
	}
	vis := buffer.VisualCol(b.Lines[b.Cur.Row], b.Cur.Col)
	if vis < b.ScrollCol {
		b.ScrollCol = max(0, vis-textW/4)
	}
	if vis >= b.ScrollCol+textW {
		b.ScrollCol = vis - textW + 1 + textW/4
	}
}

// EditorOpts is what App decides about one text pane: its contents (PaneOpts,
// for BuildTextPane) and how it is drawn (the rest, for drawPane).
type EditorOpts struct {
	PaneOpts
	Focused     bool
	Query       string
	CursorColor string
	Relative    bool
	GutterMark  func(row int) string // color of a ● before the line number (review comments), "" = none
}

// DiagColor is the color of a diagnostic of severity sev.
func DiagColor(sev int) string {
	return StyleColor(DiagStyle(screen.Severity(sevRank(sev))))
}

func sevRank(s int) int {
	if s == 0 {
		return 1
	}
	return s
}

// FirstLine is s up to its first line break.
func FirstLine(s string) string {
	if before, _, ok := strings.Cut(s, "\n"); ok {
		return before
	}
	return s
}

// reload re-reads the file from disk. Reload bumps the buffer version, but it
// is not a user edit, so a transient tab stays transient.
func (t *Tab) reload() error {
	if err := t.Buf.Reload(); err != nil {
		return err
	}
	t.transientVer = t.Buf.Version
	return nil
}
