package desk

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/lsp"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// Kind is what a Tab holds.
type Kind int

const (
	TabText Kind = iota
	TabImage
)

// Tab is one item in the editor area: a text tab (a buffer) or an image tab.
// NewTab and NewImageTab set exactly one of textPart and img, and a tab keeps
// its kind, so a tab of one kind never holds the state of the other: what only a
// text has (Buf, Preview, ...) read on an image tab is a nil dereference, not a zero
// value. Ask Kind (or IsText) before reading one on a tab that may be an image.
type Tab struct {
	*textPart               // what a text tab has; nil on an image tab
	img       *picture.View // the image of an image tab; nil on a text tab

	// a transient tab (VS Code: preview) gives way to the next one until
	// kept. Both kinds can be one (an image previewed from the file tree).
	transient bool
	openedVer int // text: buffer version when opened; an edit keeps the tab
}

// textPart is what only a text tab has.
type textPart struct {
	Buf      *buffer.Buffer // the text; the desk does not change which one it is
	colors   *syntax.Highlighter
	lang     *settings.Language
	timedVer int  // buffer version an auto-save timer was last scheduled for, or noTimer
	conflict bool // changed on disk while holding unsaved edits (already reported)

	served tabLSP // the language servers the tab is open on

	tabDiff // how diff mode shows the tab

	md markdown.Preview // the Markdown preview beside the buffer
}

// tabLSP is how a tab is open on the language servers: the servers and the
// folder they were started in, chosen when it was opened (Serve) from the
// language and kept until :lsp-restart, so that neither :config-reload nor a
// new Cargo.lock moves an open tab to another server, and the version of the
// buffer they last got.
type tabLSP struct {
	version int
	root    string
	servers []lsp.Slot
}

// tabDiff is the state diff mode keeps on a text tab.
type tabDiff struct {
	view *DiffView // set while the tab is shown as a diff (diff mode)

	head headView // the file as HEAD has it, while diff mode shows HEAD on the right (head.go)

	// set on the read-only tab that holds the base of the diff of the tab it
	// names (DiffView.Left)
	leftOf *Tab
}

// headView is the file as the commit rev has it, read-only, shown in place of
// the tab while diff mode shows HEAD on the right (head.go).
type headView struct {
	tab *Tab
	rev string
}

// NewImageTab is a tab that shows the image v.
func NewImageTab(v *picture.View) *Tab {
	t := Tab{textPart: nil, img: v, transient: false, openedVer: 0}
	return &t
}

// NewTab is a text tab holding b.
func NewTab(b *buffer.Buffer) *Tab { return newText(b, b.Path) }

// newText is a text tab holding b, colored as the file name is.
func newText(b *buffer.Buffer, name string) *Tab {
	text := textPart{
		Buf:      b,
		colors:   syntax.NewHighlighter(name),
		served:   tabLSP{version: -1, root: "", servers: nil},
		lang:     nil,
		timedVer: 0,
		conflict: false,
		view:     nil, head: headView{tab: nil, rev: ""}, leftOf: nil,
		md: markdown.NewPreview(),
	}
	t := Tab{textPart: &text, img: nil, transient: false, openedVer: 0}
	return &t
}

// Kind is whether t is a text tab or an image tab.
func (t *Tab) Kind() Kind {
	if t.textPart == nil {
		return TabImage
	}
	return TabText
}

// IsText reports whether t is a text tab (false for nil).
func (t *Tab) IsText() bool { return t != nil && t.textPart != nil }

// Image is the image of an image tab, or nil on a text tab.
func (t *Tab) Image() *picture.View { return t.img }

// Syntax is the syntax colors of a text tab.
func (t *Tab) Syntax() *syntax.Highlighter { return t.colors }

// Preview is the Markdown preview of a text tab.
func (t *Tab) Preview() *markdown.Preview { return &t.md }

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

// Dirty reports whether t holds edits that are not in its file.
func (t *Tab) Dirty() bool { return t.Kind() == TabText && t.Buf.Dirty }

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

// ReadOnlyShown reports whether t is shown read-only: the HEAD view of a file,
// or the left side of a diff.
func (t *Tab) ReadOnlyShown() bool { return t != nil && t.Kind() == TabText && t.Buf.ReadOnly }

// IsBase reports whether t is the left side of a diff, whose lines are not those of
// the file.
func (t *Tab) IsBase() bool { return t.IsText() && t.leftOf != nil }

// File is the tab of the file when t is the left side of its diff, and t
// otherwise.
func (t *Tab) File() *Tab {
	if t.IsBase() {
		return t.leftOf
	}
	return t
}

// ---- the transient tab ----

// Transient reports whether t gives way to the next file looked at.
func (t *Tab) Transient() bool { return t.transient }

// Keep makes t a normal tab.
func (t *Tab) Keep() { t.transient = false }

// Lend makes t the transient tab, until it is edited.
func (t *Tab) Lend() {
	t.transient = true
	if t.Kind() == TabText {
		t.openedVer = t.Buf.Version
	}
}

// ---- the file of the tab ----

// SaveAs gives t the file name, which it is not saved in yet. It reports whether
// that is another file than before.
func (t *Tab) SaveAs(name string) (other bool) {
	other = t.Buf.Path != name
	t.Buf.SetPath(name)
	t.colors = syntax.NewHighlighter(name)
	return other
}

// moved follows a rename of old to name on disk: old is the file of t, or a folder
// it is in.
func (t *Tab) moved(old, name string) {
	switch path := t.Path(); {
	case t.Kind() == TabText && path == old:
		t.SaveAs(name)
	case t.Kind() == TabText && strings.HasPrefix(path, old+string(filepath.Separator)):
		t.Buf.SetPath(name + path[len(old):])
	case t.Kind() == TabImage && path == old:
		t.img.Path = name
	}
}

// Reload re-reads the file from disk. It bumps the buffer version, but it
// is not a user edit, so a transient tab stays transient.
func (t *Tab) Reload() error {
	if err := t.Buf.Reload(); err != nil {
		return err
	}
	t.openedVer = t.Buf.Version
	return nil
}

// ---- the language servers of the tab ----

// Lang is the language of a text tab, nil when none is set for it.
func (t *Tab) Lang() *settings.Language { return t.lang }

// Speak sets the language of t, and its indent.
func (t *Tab) Speak(l *settings.Language) {
	t.lang = l
	t.IndentAs(l)
}

// IndentAs sets the indent of t as the settings of l say, nil for no language. The other
// revisions of its file that diff mode has made follow it.
func (t *Tab) IndentAs(l *settings.Language) {
	unit, width := "", 0
	if l != nil {
		unit, width = l.IndentUnit, l.TabWidth
	}
	t.Buf.SetIndent(unit, width)
	if t.view != nil && t.view.Left != nil {
		t.view.Left.Buf.IndentLike(t.Buf)
	}
	if t.head.tab != nil {
		t.head.tab.Buf.IndentLike(t.Buf)
	}
}

// Servers is the language servers t is open on.
func (t *Tab) Servers() []lsp.Slot { return t.served.servers }

// Root is the folder the language servers t is open on were started in.
func (t *Tab) Root() string { return t.served.root }

// Serve opens t on the language servers in slots, started in root.
func (t *Tab) Serve(root string, slots []lsp.Slot) { t.served.root, t.served.servers = root, slots }

// Filled puts s in the place of the slot i, whose server was found.
func (t *Tab) Filled(i int, s lsp.Slot) { t.served.servers[i] = s }

// AwaitsServer reports whether one of the servers of t is still being looked for.
func (t *Tab) AwaitsServer() bool { return slices.ContainsFunc(t.served.servers, lsp.Slot.Waiting) }

// Sent says that the servers have the text of t as it is now.
func (t *Tab) Sent() { t.served.version = t.Buf.Version }

// IsSent reports whether the servers have the text of t as it is now.
func (t *Tab) IsSent() bool { return t.served.version == t.Buf.Version }
