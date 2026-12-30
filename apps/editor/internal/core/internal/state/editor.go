package state

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/config"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/lspdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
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
	servers []lsp.Slot
}

// headView is the file as the commit rev has it, read-only, shown in place of
// the tab while diff mode shows HEAD on the right (diffhead.go).
type headView struct {
	tab *Tab
	rev string
}

// Tab is one item in the editor area: a text tab (a buffer) or an image tab.
// NewTab and NewImageTab set exactly one of textPart and img, and a tab keeps
// its kind, so a tab of one kind never holds the state of the other: a text
// field (Buf, Md, ...) read on an image tab is a nil dereference, not a zero
// value. Ask Kind (or IsText) before reading one on a tab that may be an image.
type Tab struct {
	*textPart               // what a text tab has; nil on an image tab
	img       *picture.View // the image of an image tab; nil on a text tab

	// a transient tab (VS Code: preview) gives way to the next one until
	// kept. Both kinds can be one (an image previewed from the file tree).
	Transient    bool
	transientVer int // text: buffer version when opened; an edit keeps the tab
}

// textPart is what only a text tab has.
type textPart struct {
	Buf      *buffer.Buffer
	Hl       *syntax.Highlighter
	Lang     *config.Language
	AutoVer  int  // buffer version an auto-save timer was last scheduled for, or noTimer
	conflict bool // changed on disk while holding unsaved edits (already reported)

	lspOn tabLSP // the language servers the tab is open on

	tabDiff // how diff mode shows the tab

	Md markdown.Preview // the Markdown preview beside the buffer (preview.go)
}

// tabDiff is the state diff mode keeps on a text tab.
type tabDiff struct {
	Dv *DiffView // set while the tab is shown as a diff (diff mode)

	head headView // the file as HEAD has it, while diff mode shows HEAD on the right (diffhead.go)

	// set on the read-only tab that holds the base of the diff of the tab it
	// names (DiffView.Left, diffleft.go)
	leftOf *Tab
}

// NewImageTab is a tab that shows the image v.
func NewImageTab(v *picture.View) *Tab {
	tab2 := Tab{textPart: nil, img: v, Transient: false, transientVer: 0}
	return &tab2
}

// NewTab is a text tab holding b.
func NewTab(b *buffer.Buffer) *Tab {
	text := textPart{
		Buf:      b,
		Hl:       syntax.NewHighlighter(b.Path),
		lspOn:    tabLSP{version: -1, servers: nil},
		Lang:     nil,
		AutoVer:  0,
		conflict: false,
		Dv:       nil,
		head:     headView{tab: nil, rev: ""},
		leftOf:   nil,
		Md:       markdown.Preview{Mode: markdown.PreviewOff, W: 0, Top: 0},
	}
	tab2 := Tab{textPart: &text, img: nil, Transient: false, transientVer: 0}
	return &tab2
}

// Kind is whether t is a text tab or an image tab.
func (t *Tab) Kind() tabKind {
	if t.textPart == nil {
		return TabImage
	}
	return TabText
}

// IsText reports whether t is a text tab (false for nil).
func (t *Tab) IsText() bool { return t != nil && t.textPart != nil }

// Image is the image of an image tab, or nil on a text tab.
func (t *Tab) Image() *picture.View { return t.img }

// Title is the name the tab bar shows for t.
func (t *Tab) Title() string {
	switch t.Kind() {
	case TabImage:
		return cells.Visible(t.Image().Name())
	case TabText:
		// handled after the switch
	}
	return cells.Visible(t.Buf.Name())
}

func (t *Tab) dirty() bool { return t.Kind() == TabText && t.Buf.Dirty }

// Path is the file t shows, or "" when it has none.
func (t *Tab) Path() string {
	switch t.Kind() {
	case TabText:
		return t.Buf.Path
	case TabImage:
		return t.Image().Path
	}
	return ""
}

// GutterWidthFor is the width of the line numbers column for a file of total
// lines: a mark cell (diagnostic or diff sign), the number, and one space.
func GutterWidthFor(total int) int { return len(fmt.Sprint(total)) + 2 }

// GutterWidth is the width of the line number gutter for b.
func GutterWidth(b *buffer.Buffer) int { return GutterWidthFor(len(b.Lines)) }

// EditorOpts is what App decides about one text pane: its contents (PaneOpts,
// for BuildTextPane) and how it is drawn (the rest, for drawPane).
type EditorOpts struct {
	PaneOpts
	Focused  bool
	Cursor   style.Style // the color of the cursors, which is the mode's
	Relative bool
}

// DiagColor is the color of a diagnostic of severity sev.
func DiagColor(sev int) string {
	return theme.Color(lspdata.DiagStyle(lspdata.SeverityOf(sev)))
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

// EditorOpts are the options a text pane of t is drawn with; focused says
// whether its pane has the focus.
func (a *State) EditorOpts(t *Tab, focused bool) EditorOpts {
	var point *[2]int
	if s, e, ok := a.pointLit(t); ok {
		point = &[2]int{s, e}
	}
	cursor := style.StyleCursor
	switch a.editKeys.Mode() {
	case editkeys.Insert:
		cursor = style.StyleModeInsert
	case editkeys.Select:
		cursor = style.StyleModeSelect
	case editkeys.Normal:
		// the theme's cursor color
	}
	var extras []extraCursor
	for _, r := range t.Buf.Extra() {
		var anchor *buffer.Pos
		if r.HasAnchor {
			anchor = &r.Anchor
		}
		c := a.editKeys.CursorCell(t.Buf, anchor, r.Cur)
		sel := [2]buffer.Pos{c, c}
		if r.HasAnchor && r.Anchor != r.Cur {
			sel = [2]buffer.Pos{r.Start(), r.End()}
		}
		extras = append(extras, extraCursor{cursor: c, sel: sel})
	}
	return EditorOpts{
		Focused: focused && !a.find.Open() && !a.cmd.Open,
		Cursor:  cursor,
		// Helix draws the cursor on the last selected character
		cursorAt:     a.editKeys.CursorCell(t.Buf, t.Buf.Anchor, t.Buf.Cur),
		Relative:     a.relativeLineNumbers(),
		IndentGuides: a.cfg.Editor.IndentGuides,
		title:        a.TitleOf(t),
		diags:        a.out.lsp.Diagnostics(t.Buf.Path),
		extras:       extras,
		point:        point,
		marks:        a.marksOn(t),
		bubble:       a.bubbleRoom(t),
	}
}

// editBuf edits, with f, the text that the cursor is in (editTab).
func (a *State) editBuf(f func(b *buffer.Buffer)) {
	if t := a.editTab(); t != nil {
		f(t.Buf)
		a.follow = true
	}
}

// typedInto is the buffer that a key types text into, or nil: the keys are not
// the editor's, or it is not in insert mode.
func (a *State) typedInto() *buffer.Buffer {
	if t := a.CurText(); t != nil && a.regions.Focus() == regions.FocusEditor && a.editKeys.Mode() == editkeys.Insert {
		return t.Buf
	}
	return nil
}

func (a *State) toggleComment(t *Tab) {
	if t.IsText() {
		t.Buf.ToggleComment(syntax.CommentPrefix(a.syntaxName(t)))
		a.follow = true
	}
}
