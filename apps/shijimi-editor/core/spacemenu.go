package core

import (
	"slices"
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// KeyItem is one row of a list of keys (the guide of the Space tree, the `?`
// list of a place, the foot of the search window): the key and the key of its
// translated label.
type KeyItem struct {
	Key, Label string
}

// when holds the states a row of the Space tree is usable in. A row with no
// bit is usable in any state except while the Markdown preview fills the
// editor area (its key could act on a buffer that cannot be seen); inFull lets
// it work there too, and each other bit narrows the states. Only the Space
// tree reads it: the rows of a place (areakeys.go) work whenever the place has
// the keys.
type when uint8

const (
	textTab   when = 1 << iota // only when the current tab is a text tab
	diffMode                   // only in diff mode
	prShown                    // only while comparing with a PR (reviewing)
	inFull                     // also while the Markdown preview fills the editor area
	notSingle                  // not in single-file mode
)

// keyNode is one row of a table of keys: the Space tree, or the table of a
// place (areaTables). A leaf has run, which its key runs; a group (only in
// the Space tree) has rows, the next level, and title, the heading of that
// level's guide. The guide and the keys accepted both come from the table, so
// a row added to it is shown and works, and a key that is not in it does
// nothing there.
type keyNode struct {
	key   string
	label string   // key of the translated label in the guide
	also  []string // other keys that run the same leaf (not shown in the guide)
	when  when     // a row in a group also needs the group to be usable
	// ok, when set, is one more condition for the row to be usable: shown in
	// the guide and run by its key. Rows of a place may share a key when their
	// ok never hold at once (a key that means one thing or another by state).
	ok    func(a *Core) bool
	run   func(a *Core) []Effect
	rows  []keyNode
	title string // a group's heading
}

// spaceTree is the Space tree. It is built in init because its leaves reach
// code that reads it (the command palette runs Space v leaves through it).
var spaceTree []keyNode

func init() { spaceTree = buildSpaceTree() }

func buildSpaceTree() []keyNode {
	return []keyNode{
		{key: "f", label: "space.openfile", when: inFull | notSingle, run: func(a *Core) []Effect { return a.Pal.Show(a.Root, "") }},
		{key: "b", label: "space.files", title: "space.files.title", when: inFull, rows: []keyNode{
			{key: "b", label: "space.buffers", when: inFull | notSingle, run: (*Core).BufferPicker},
			{key: "s", label: "space.save", when: inFull, run: (*Core).save},
			{key: "S", label: "space.saveall", when: inFull, run: (*Core).saveAll},
			{key: "n", label: "space.newfile", when: inFull | notSingle, run: (*Core).newFile},
			{key: "d", label: "space.close", when: inFull, run: func(a *Core) []Effect { return a.ExecCommand("bc") }},
			{key: "o", label: "space.closeothers", when: inFull, run: func(a *Core) []Effect { return a.ExecCommand("bco") }},
			{key: "D", label: "space.closeall", when: inFull, run: func(a *Core) []Effect { return a.ExecCommand("bca") }},
			{key: "r", label: "space.reload", when: inFull | textTab, run: func(a *Core) []Effect { return a.ExecCommand("reload") }},
			{key: "y", label: "space.copyrel", when: inFull, run: func(a *Core) []Effect { return a.ExecCommand("copy-rel") }},
			{key: "Y", label: "space.copyabs", when: inFull, run: func(a *Core) []Effect { return a.ExecCommand("copy-abs") }},
		}},
		{key: "/", label: "space.grep", when: inFull | notSingle, run: func(a *Core) []Effect { return a.OpenSearch(FQuery) }},
		{key: "e", label: "app.pane.tree", when: inFull | notSingle, run: (*Core).spaceTreeFocus},
		{key: "t", label: "app.pane.terminal", when: inFull | notSingle, run: (*Core).ToggleTerm},
		{key: "m", label: "space.preview", when: inFull, run: (*Core).TogglePreview},
		{key: "a", label: "space.sendagent", when: inFull | notSingle, run: (*Core).SendContext},
		{key: "i", label: "app.pane.suggest", when: inFull | notSingle, run: (*Core).toggleAgentPanel},
		{key: "y", label: "space.copy", when: inFull | textTab, run: (*Core).copySystem},
		{key: "p", label: "space.pasteafter", when: textTab, run: func(a *Core) []Effect { return a.pasteSystem(true) }},
		{key: "P", label: "space.pastebefore", when: textTab, run: func(a *Core) []Effect { return a.pasteSystem(false) }},
		{key: "l", label: "space.lsp", title: "space.lsp.title", when: inFull, rows: []keyNode{
			{key: "r", label: "space.rename", when: textTab, run: (*Core).rename},
			{key: ".", label: "lspui.codeactions", when: textTab, run: (*Core).codeAction},
			{key: "s", label: "space.symbols", when: textTab | notSingle, run: (*Core).documentSymbols},
			{key: "S", label: "space.wsymbols", when: textTab, run: (*Core).workspaceSymbols},
			{key: "d", label: "space.diagnostics", when: inFull | notSingle, run: (*Core).diagnosticPicker},
			{key: "f", label: "space.format", when: textTab, run: func(a *Core) []Effect { return a.Format(false) }},
			{key: "p", label: "space.signature", when: textTab, run: func(a *Core) []Effect { return a.signatureHelp(true) }},
			{key: "R", label: "space.lsprestart", when: inFull | notSingle, run: func(a *Core) []Effect { return a.ExecCommand("lsp-restart") }},
		}},
		{key: "g", label: "space.diff", title: "space.diff.title", when: inFull | notSingle, rows: []keyNode{
			{key: "p", label: "space.diffpr", when: inFull, run: func(a *Core) []Effect { return a.OpenDiff(BasePR) }},
			{key: "h", label: "space.diffhead", when: inFull, run: func(a *Core) []Effect { return a.OpenDiff(BaseHead) }},
			{key: "x", label: "space.diffcycle", when: inFull | diffMode, run: (*Core).CycleSides},
			{key: "c", label: "app.pane.changes", when: inFull | diffMode, run: (*Core).focusChangesList},
		}},
		{key: "v", label: "space.review", title: "app.reviewhint", when: inFull | prShown | notSingle, rows: []keyNode{
			{key: "c", label: "rv.item.comment", when: inFull, run: (*Core).commentLines},
			{key: "C", label: "rv.item.filecomment", when: inFull, run: (*Core).commentFile},
			{key: "t", label: "rv.item.thread", when: inFull, run: (*Core).openThread},
			{key: "v", label: "rv.item.viewed", when: inFull, run: (*Core).toggleViewed},
			{key: "A", label: "rv.item.approve", when: inFull, run: func(a *Core) []Effect { return a.startSubmit("APPROVE") }},
			{key: "R", label: "rv.item.request", when: inFull, run: func(a *Core) []Effect { return a.startSubmit("REQUEST_CHANGES") }},
			{key: "S", label: "rv.item.commentonly", when: inFull, run: func(a *Core) []Effect { return a.startSubmit("COMMENT") }},
			{key: "y", label: "rv.item.copyurl", when: inFull, run: (*Core).copyPRURL},
			{key: "o", label: "rv.item.openurl", when: inFull, run: (*Core).openPRURL},
		}},
		{key: "w", label: "space.window", title: "win.hint", when: inFull | notSingle, rows: []keyNode{
			{key: "v", label: "win.item.split", also: []string{"s"}, when: inFull, run: (*Core).SplitOpen},
			{key: "h", label: "win.item.left", also: []string{"left"}, when: inFull, run: func(a *Core) []Effect { return a.FocusPane(0) }},
			{key: "l", label: "win.item.right", also: []string{"right"}, when: inFull, run: func(a *Core) []Effect { return a.FocusPane(1) }},
			{key: "w", label: "win.item.other", when: inFull, run: (*Core).focusOtherPane},
			{key: "q", label: "win.item.close", when: inFull, run: func(a *Core) []Effect { a.closeSplit(false); return nil }},
			{key: "o", label: "win.item.only", when: inFull, run: func(a *Core) []Effect { a.closeSplit(true); return nil }},
			{key: "r", label: "win.item.resize", when: inFull, run: (*Core).StartResize},
			{key: "b", label: "win.item.sidebar", when: inFull, run: func(a *Core) []Effect { a.ToggleSide(); return nil }},
		}},
		{key: "o", label: "space.settings", title: "space.settings.title", when: inFull, rows: []keyNode{
			{key: "t", label: "space.theme", when: inFull, run: (*Core).themePicker},
			{key: "r", label: "space.configreload", when: inFull, run: func(a *Core) []Effect { return a.ExecCommand("config-reload") }},
		}},
		{key: "q", label: "space.quit", title: "space.quit.title", when: inFull, rows: []keyNode{
			{key: "q", label: "space.quit.quit", when: inFull, run: func(a *Core) []Effect { return a.ExecCommand("q") }},
			{key: "Q", label: "space.quit.force", when: inFull, run: func(a *Core) []Effect { return a.ExecCommand("q!") }},
			{key: "w", label: "space.quit.saveall", when: inFull, run: func(a *Core) []Effect { return a.ExecCommand("wqa") }},
		}},
		{key: "?", label: "space.commands", when: inFull | notSingle, run: func(a *Core) []Effect { return a.Pal.Show(a.Root, ">") }},
	}
}

// spaceGroupPending is the Pending of the group key of the first level of the
// Space tree ("space w"). Pending " " is the first level itself.
func spaceGroupPending(key string) string { return "space " + key }

// InSpaceTree reports whether the next key goes to the Space tree: after Space,
// or after Space and a group key.
func (a *Core) InSpaceTree() bool { return a.Pending == " " || strings.HasPrefix(a.Pending, "space ") }

// spaceLevel is the level of the Space tree the next key picks from, and the
// group it is in (nil on the first level).
func (a *Core) spaceLevel() ([]keyNode, *keyNode) {
	if a.Pending == " " {
		return spaceTree, nil
	}
	g := findKeyNode(spaceTree, strings.TrimPrefix(a.Pending, "space "))
	if g == nil || g.rows == nil {
		return nil, nil
	}
	return g.rows, g
}

// findKeyNode is the row of rows that key picks, or nil.
func findKeyNode(rows []keyNode, key string) *keyNode {
	for i := range rows {
		if rows[i].key == key || slices.Contains(rows[i].also, key) {
			return &rows[i]
		}
	}
	return nil
}

// usable reports whether row n can be used now: whether the guide shows it
// and its key runs it. A group is usable when one of its rows is.
func (a *Core) usable(n *keyNode) bool {
	w := n.when
	if a.single && w&notSingle != 0 {
		return false
	}
	t := a.Cur()
	if w&textTab != 0 && (t == nil || t.Kind != TabText) {
		return false
	}
	if w&inFull == 0 && t != nil && t.Kind == TabText && a.FullPreview(t) {
		return false
	}
	if w&diffMode != 0 && !a.Gd.On {
		return false
	}
	if w&prShown != 0 && !a.PrShown() {
		return false
	}
	if !a.rowOK(n) {
		return false
	}
	if n.rows != nil {
		for i := range n.rows {
			if a.usable(&n.rows[i]) {
				return true
			}
		}
		return false
	}
	return true
}

// spaceKey runs key on the level of the Space tree that Pending is at, and
// clears Pending: a leaf runs, a group waits for the next key (Pending is the
// group's). A key that is not a usable row of the level does nothing.
func (a *Core) spaceKey(key string) []Effect {
	rows, group := a.spaceLevel()
	a.Pending = ""
	a.onLeft = false // the leader acts on the file, not on the left side of diff mode
	if group != nil && !a.usable(group) {
		return nil
	}
	n := findKeyNode(rows, key)
	if n == nil || !a.usable(n) {
		return nil
	}
	if n.rows != nil {
		a.Pending = spaceGroupPending(n.key)
		return nil
	}
	return n.run(a)
}

// spaceKeyAllowed reports whether key may be pressed over the full-width
// Markdown preview while the Space tree waits for it.
func (a *Core) spaceKeyAllowed(key string) bool {
	if key == "esc" {
		return true
	}
	rows, _ := a.spaceLevel()
	n := findKeyNode(rows, key)
	return n != nil && a.usable(n)
}

// SpaceMode runs Space and then keys, as if they were pressed one after
// another: SpaceMode("g", "p") is Space g p.
func (a *Core) SpaceMode(keys ...string) []Effect {
	a.Pending = " "
	var out []Effect
	for _, k := range keys {
		out = append(out, a.spaceKey(k)...)
	}
	return out
}

// SpaceMenu is the guide of the level of the Space tree waiting for a key: its
// heading and the rows usable now. ok is false when no level is waiting.
func (a *Core) SpaceMenu() (title msg.Msg, items []KeyItem, ok bool) {
	if !a.InSpaceTree() || a.Pal.Open || a.CmdOpen {
		return msg.Msg{}, nil, false
	}
	rows, group := a.spaceLevel()
	title = msg.S(" Space")
	if group != nil {
		title = msg.T(group.title)
	}
	for i := range rows {
		if a.usable(&rows[i]) {
			items = append(items, KeyItem{Key: rows[i].key, Label: rows[i].label})
		}
	}
	return title, items, true
}

// ---- leaves that are more than a call ----

// spaceTreeFocus is Space e: go to the file tree.
func (a *Core) spaceTreeFocus() []Effect {
	// The tree is the GUI's: ask it for the focus instead of moving to our own.
	if a.treeHidden && a.guiExplorer != nil && a.guiExplorer() == nil {
		return nil
	}
	a.SetSide(true)
	return a.SetFocus(FocusExplorer)
}

// copySystem is Space y: copy the selection (or the character under the
// cursor) to the system clipboard.
func (a *Core) copySystem() []Effect {
	if t := a.sideTab(); t != nil && t.Kind == TabText {
		s, e := t.Buf.SelectionOrChar()
		a.CopyText(t.Buf.TextRange(s, e))
		a.InfoText(msg.T("helix.copied"))
	}
	return nil
}

// pasteSystem is Space p / Space P: paste the system clipboard after or
// before the selection.
func (a *Core) pasteSystem(after bool) []Effect {
	if a.DiffLeft(a.Cur()) != nil { // the left side cannot be changed
		a.Fail(msg.Err("gd.readonlyleft"))
		return nil
	}
	if t := a.Cur(); t != nil && t.Kind == TabText {
		if s, ok := ReadSystemClipboard(); ok {
			a.paste(t.Buf, s, after)
		}
	}
	return nil
}

// MenuOverlay is a menu of key items titled title (the guide of the Space tree
// or the `?` list of a place), as a screen.Overlay. Each Item has the
// translated label in Label and the key, as KeyName shows it, in Detail. It has no
// place in a pane (the drawer puts it in a corner). It changes nothing.
// Drawing it as cells is drawMenu's work.
func MenuOverlay(title msg.Msg, items []KeyItem) screen.Overlay {
	ov := screen.Overlay{Kind: screen.OverlayMenu, Title: title}
	for _, it := range items {
		ov.Items = append(ov.Items, screen.Item{Label: msg.T(it.Label), Detail: msg.S(KeyName(it.Key))})
	}
	return ov
}

// KeyTableLabels is the key of every label and heading in the Space tree and
// the tables of the places, so that a test can check each has a string.
func KeyTableLabels() []string {
	var out []string
	var walk func(rows []keyNode)
	walk = func(rows []keyNode) {
		for _, n := range rows {
			out = append(out, n.label)
			if n.rows != nil {
				out = append(out, n.title)
				walk(n.rows)
			}
		}
	}
	walk(spaceTree)
	for _, ar := range Areas() {
		if t := areaTables[ar]; t.title != "" {
			out = append(out, t.title)
		}
		walk(areaTables[ar].rows)
	}
	return out
}
