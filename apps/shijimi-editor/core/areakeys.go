package core

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// The keys of a place (the file tree, CHANGES, a review card, the suggestion
// panel, an agent's proposed change, the search window) work only while that
// place has them. Each place has one table of keyNode, the same rows as the
// Space tree: the keys it accepts and its `?` list both come from that table,
// so a row added here is listed and works, and a key that is not here is not
// the place's.

// Area is a place that has its own keys.
type Area uint8

const (
	AreaNone     Area = iota
	AreaTree          // the file tree
	AreaChanges       // CHANGES in diff mode
	AreaCard          // a review card
	AreaSuggest       // the suggestion panel
	AreaProposal      // a change an agent proposes
	AreaSearch        // the search window (no `?` list: it shows its keys at its foot)
	AreaTour          // a tour (shj tour), while the editor has the keys in Normal mode
)

// Areas is every place with its own keys.
func Areas() []Area {
	return []Area{AreaTree, AreaChanges, AreaCard, AreaSuggest, AreaProposal, AreaSearch, AreaTour}
}

// areaTable is the table of a place: the heading of its `?` list and its rows.
type areaTable struct {
	title string
	rows  []keyNode
}

// areaTables is the table of every place. Like spaceTree it is built in init,
// because its leaves reach code that reads it.
var areaTables map[Area]areaTable

func init() { areaTables = buildAreaTables() }

// helpRow is the `?` row of the table of ar: it opens the list (the list
// being open, `?` closes it before the table is read).
func helpRow(ar Area) keyNode {
	return keyNode{key: "?", label: "areakey.help", run: func(a *Core) []Effect { a.keyHelp = ar; return nil }}
}

// The rows that are the same in several places.
var (
	spaceRow   = keyNode{key: "space", label: "areakey.space", run: func(a *Core) []Effect { a.Pending = " "; return nil }}
	cmdlineRow = keyNode{key: ":", label: "areakey.cmdline", run: func(a *Core) []Effect { return a.openCmdline(":") }}
)

func buildAreaTables() map[Area]areaTable {
	return map[Area]areaTable{
		AreaTree:     treeTable(),
		AreaChanges:  changesTable(),
		AreaCard:     cardTable(),
		AreaSuggest:  suggestTable(),
		AreaProposal: proposalTable(),
		AreaSearch:   searchTable(),
		AreaTour:     tourTable(),
	}
}

// treeTable is the table of the file tree.
func treeTable() areaTable {
	e := func(a *Core) *Explorer { return a.Explorer }
	half := func(a *Core) int { return (a.ScreenH() - 3) / 2 }
	return areaTable{title: "areakey.tree.title", rows: []keyNode{
		{key: "j", also: []string{"down"}, label: "areakey.down", run: func(a *Core) []Effect { e(a).Sel = min(len(e(a).Flat)-1, e(a).Sel+1); return nil }},
		{key: "k", also: []string{"up"}, label: "areakey.up", run: func(a *Core) []Effect { e(a).Sel = max(0, e(a).Sel-1); return nil }},
		{key: "ctrl+d", also: []string{"pgdown"}, label: "areakey.halfdown", run: func(a *Core) []Effect { e(a).Sel = min(len(e(a).Flat)-1, e(a).Sel+half(a)); return nil }},
		{key: "ctrl+u", also: []string{"pgup"}, label: "areakey.halfup", run: func(a *Core) []Effect { e(a).Sel = max(0, e(a).Sel-half(a)); return nil }},
		{key: "g", also: []string{"home"}, label: "areakey.top", run: func(a *Core) []Effect { e(a).Sel = 0; return nil }},
		{key: "G", also: []string{"end"}, label: "areakey.bottom", run: func(a *Core) []Effect { e(a).Sel = len(e(a).Flat) - 1; return nil }},
		{key: "enter", also: []string{"o"}, label: "areakey.tree.open", run: (*Core).treeOpen},
		{key: "l", also: []string{"right"}, label: "areakey.tree.peek", run: (*Core).treePeek},
		{key: "h", also: []string{"left"}, label: "areakey.tree.parent", run: func(a *Core) []Effect { e(a).collapseOrParent(); return nil }},
		{key: "a", also: []string{"n"}, label: "areakey.tree.newfile", run: func(a *Core) []Effect { return a.newFileIn(e(a).targetDir()) }},
		{key: "A", also: []string{"N"}, label: "areakey.tree.newfolder", run: (*Core).newFolder},
		{key: "r", label: "areakey.tree.rename", run: (*Core).renameFile},
		{key: "d", also: []string{"delete"}, label: "areakey.tree.delete", run: (*Core).deleteFile},
		{key: "y", label: "areakey.tree.copyrel", run: func(a *Core) []Effect { return a.treeCopyPath(false) }},
		{key: "Y", label: "areakey.tree.copyabs", run: func(a *Core) []Effect { return a.treeCopyPath(true) }},
		{key: "R", label: "areakey.tree.refresh", run: func(a *Core) []Effect { e(a).Refresh(); a.InfoText(msg.T("app.treerefreshed")); return nil }},
		{key: "tab", label: "areakey.tree.next", run: (*Core).treeNext},
		{key: "esc", also: []string{"q"}, label: "areakey.toeditor", run: func(a *Core) []Effect {
			if len(a.Tabs) > 0 {
				return a.SetFocus(FocusEditor)
			}
			return nil
		}},
		spaceRow, cmdlineRow, helpRow(AreaTree),
	}}
}

// changesTable is the table of CHANGES.
func changesTable() areaTable {
	return areaTable{title: "areakey.changes.title", rows: []keyNode{
		{key: "j", also: []string{"down"}, label: "areakey.down", run: func(a *Core) []Effect { a.Gd.move(1); return nil }},
		{key: "k", also: []string{"up"}, label: "areakey.up", run: func(a *Core) []Effect { a.Gd.move(-1); return nil }},
		{key: "g", also: []string{"home"}, label: "areakey.top", run: func(a *Core) []Effect { a.Gd.move(-len(a.Gd.Rows)); return nil }},
		{key: "G", also: []string{"end"}, label: "areakey.bottom", run: func(a *Core) []Effect { a.Gd.move(len(a.Gd.Rows)); return nil }},
		{key: "enter", also: []string{"o"}, label: "areakey.changes.open", run: (*Core).changesOpen},
		{key: "l", also: []string{"right"}, label: "areakey.changes.peek", run: (*Core).changesPeek},
		{key: "h", also: []string{"left"}, label: "areakey.tree.parent", run: (*Core).changesParent},
		{key: "s", label: "areakey.changes.split", run: func(a *Core) []Effect { a.ToggleSplit(); return nil }},
		{key: "x", label: "space.diffcycle", run: (*Core).CycleSides},
		{key: "r", also: []string{"R"}, label: "areakey.changes.reload", run: func(a *Core) []Effect {
			if a.Gd.Base == BasePR && a.Gd.Pr != nil {
				return a.ReloadPR()
			}
			return a.ReloadChanges()
		}},
		{key: "tab", label: "areakey.changes.tree", run: func(a *Core) []Effect { return a.SetFocus(FocusExplorer) }},
		{key: "esc", also: []string{"q"}, label: "areakey.toeditor", run: func(a *Core) []Effect {
			if len(a.Tabs) > 0 {
				return a.SetFocus(FocusEditor)
			}
			return a.SetFocus(FocusExplorer)
		}},
		spaceRow, cmdlineRow, helpRow(AreaChanges),
	}}
}

// cardTable is the table of a review card.
func cardTable() areaTable {
	pending := func(a *Core) bool { return a.Card.Thread.Pending }
	return areaTable{title: "areakey.card.title", rows: []keyNode{
		{key: "j", also: []string{"down"}, label: "areakey.scrolldown", run: func(a *Core) []Effect { a.Card.scroll++; return nil }},
		{key: "k", also: []string{"up"}, label: "areakey.scrollup", run: func(a *Core) []Effect { a.Card.scroll = max(0, a.Card.scroll-1); return nil }},
		{key: "ctrl+d", also: []string{"pgdown"}, label: "areakey.scrolldown5", run: func(a *Core) []Effect { a.Card.scroll += 5; return nil }},
		{key: "ctrl+u", also: []string{"pgup"}, label: "areakey.scrollup5", run: func(a *Core) []Effect { a.Card.scroll = max(0, a.Card.scroll-5); return nil }},
		{key: "enter", label: "areakey.card.goto", run: func(a *Core) []Effect { c := a.Card; a.Card = nil; return a.gotoThread(c) }},
		// A key with two meanings has a row for each, and ok picks the one that
		// is usable now.
		{key: "r", label: "areakey.card.edit", ok: pending, run: (*Core).cardEdit},
		{key: "r", label: "areakey.card.reply", ok: func(a *Core) bool { return !pending(a) }, run: (*Core).cardReply},
		{key: "x", label: "areakey.card.delete", ok: pending, run: (*Core).cardDelete},
		{key: "x", label: "areakey.card.resolve", ok: func(a *Core) bool { return !pending(a) && !a.Card.Thread.Resolved }, run: (*Core).cardResolve},
		{key: "x", label: "areakey.card.reopen", ok: func(a *Core) bool { return !pending(a) && a.Card.Thread.Resolved }, run: (*Core).cardResolve},
		{key: "s", label: "areakey.card.apply", ok: func(a *Core) bool { return !pending(a) && suggestion(a.Card.Thread) != nil }, run: func(a *Core) []Effect { return a.applySuggestion(a.Card) }},
		{key: "esc", also: []string{"q"}, label: "areakey.card.close", run: func(a *Core) []Effect { a.Card = nil; return nil }},
		helpRow(AreaCard),
	}}
}

// suggestTable is the table of the suggestion panel.
func suggestTable() areaTable {
	hasSuggestions := func(a *Core) bool { return len(a.Suggestions()) > 0 }
	hasPerms := func(a *Core) bool { return len(a.Ag.Perms) > 0 }
	return areaTable{title: "areakey.suggest.title", rows: []keyNode{
		{key: "j", also: []string{"down"}, label: "areakey.suggest.next", ok: hasSuggestions, run: func(a *Core) []Effect {
			a.Sg.Sel = Clamp(a.Sg.Sel+1, 0, max(0, len(a.Suggestions())-1))
			return nil
		}},
		{key: "k", also: []string{"up"}, label: "areakey.suggest.prev", ok: hasSuggestions, run: func(a *Core) []Effect {
			a.Sg.Sel = Clamp(a.Sg.Sel-1, 0, max(0, len(a.Suggestions())-1))
			return nil
		}},
		{key: "enter", label: "areakey.suggest.run", ok: hasSuggestions, run: (*Core).runSuggestion},
		{key: "x", label: "areakey.suggest.dismiss", ok: hasSuggestions, run: func(a *Core) []Effect { a.dismissSuggestion(); return nil }},
		{key: "y", label: "areakey.suggest.allow", ok: hasPerms, run: func(a *Core) []Effect { a.AnswerPermission(true); return nil }},
		{key: "n", label: "areakey.suggest.deny", ok: hasPerms, run: func(a *Core) []Effect { a.AnswerPermission(false); return nil }},
		{key: "c", label: "areakey.suggest.cancel", run: func(a *Core) []Effect { a.cancelAgent(); return nil }},
		{key: "ctrl+u", also: []string{"pgup"}, label: "areakey.suggest.older", run: func(a *Core) []Effect { a.Ag.Scroll += 10; return nil }},
		{key: "ctrl+d", also: []string{"pgdown"}, label: "areakey.suggest.newer", run: func(a *Core) []Effect { a.Ag.Scroll = max(0, a.Ag.Scroll-10); return nil }},
		{key: "G", also: []string{"end"}, label: "areakey.suggest.latest", run: func(a *Core) []Effect { a.Ag.Scroll = 0; return nil }},
		{key: "esc", also: []string{"tab"}, label: "areakey.toeditor", run: (*Core).leaveAgentPanel},
		spaceRow, cmdlineRow, helpRow(AreaSuggest),
	}}
}

// proposalTable is the table of a change an agent proposes.
func proposalTable() areaTable {
	return areaTable{title: "areakey.proposal.title", rows: []keyNode{
		{key: "enter", also: []string{"y"}, label: "areakey.proposal.accept", run: func(a *Core) []Effect { a.resolveProposal(a.PropView().Proposal, true); return nil }},
		{key: "esc", also: []string{"ctrl+c", "n", "q"}, label: "areakey.proposal.reject", run: func(a *Core) []Effect { a.resolveProposal(a.PropView().Proposal, false); return nil }},
		{key: "j", also: []string{"down", "ctrl+d", "pgdown"}, label: "areakey.scrolldown", run: func(a *Core) []Effect { a.PropView().Scroll++; return nil }},
		{key: "k", also: []string{"up", "ctrl+u", "pgup"}, label: "areakey.scrollup", run: func(a *Core) []Effect { p := a.PropView(); p.Scroll = max(0, p.Scroll-1); return nil }},
		helpRow(AreaProposal),
	}}
}

// searchTable is the table of the search window. The search window types every
// other key into its fields, so it has no `?` row; the order is the order of
// its foot, which drops the last rows that do not fit.
func searchTable() areaTable {
	hasHit := func(a *Core) bool { return a.Search.Cur() != nil }
	return areaTable{rows: []keyNode{
		{key: "enter", label: "areakey.search.open", ok: hasHit, run: (*Core).searchOpenHit},
		{key: "tab", label: "areakey.search.next", run: func(a *Core) []Effect { return a.Search.FocusField(a.Search.Field + 1) }},
		{key: "esc", also: []string{"ctrl+c"}, label: "areakey.search.close", run: func(a *Core) []Effect { a.Search.close(); return nil }},
		{key: "alt+1", label: "areakey.search.replaceone", run: (*Core).searchReplaceOne},
		{key: "alt+enter", label: "areakey.search.replaceall", run: (*Core).searchReplaceAll},
		{key: "ctrl+x", also: []string{"alt+x"}, label: "areakey.search.exclude", ok: hasHit, run: func(a *Core) []Effect { a.Search.toggleSkip(); return nil }},
		{key: "alt+c", label: "areakey.search.case", run: func(a *Core) []Effect { a.Search.CaseSens = !a.Search.CaseSens; return a.searchNow() }},
		{key: "alt+w", label: "areakey.search.word", run: func(a *Core) []Effect { a.Search.Word = !a.Search.Word; return a.searchNow() }},
		{key: "alt+r", label: "areakey.search.regex", run: func(a *Core) []Effect { a.Search.Regex = !a.Search.Regex; return a.searchNow() }},
		{key: "alt+p", label: "areakey.search.preserve", run: func(a *Core) []Effect { a.Search.KeepCase = !a.Search.KeepCase; return a.searchNow() }},
		{key: "shift+tab", label: "areakey.search.prev", run: func(a *Core) []Effect { return a.Search.FocusField(a.Search.Field - 1) }},
		{key: "down", also: []string{"ctrl+j"}, label: "areakey.down", ok: hasHit, run: func(a *Core) []Effect { a.Search.move(1); return nil }},
		{key: "up", also: []string{"ctrl+k"}, label: "areakey.up", ok: hasHit, run: func(a *Core) []Effect { a.Search.move(-1); return nil }},
		{key: "pgdown", label: "areakey.pagedown", ok: hasHit, run: func(a *Core) []Effect { a.Search.move(max(1, a.Search.BodyH-1)); return nil }},
		{key: "pgup", label: "areakey.pageup", ok: hasHit, run: func(a *Core) []Effect { a.Search.move(-max(1, a.Search.BodyH-1)); return nil }},
	}}
}

// areaRow is the row of rows that key picks now: the first row with the key
// whose ok holds, or, when none holds, the first row with the key (which then
// does nothing). It is nil when the key is not in rows.
func (a *Core) areaRow(rows []keyNode, key string) *keyNode {
	var first *keyNode
	for i := range rows {
		n := &rows[i]
		if n.key != key && !slices.Contains(n.also, key) {
			continue
		}
		if a.rowOK(n) {
			return n
		}
		if first == nil {
			first = n
		}
	}
	return first
}

// rowOK reports whether ok of row n lets it be used now.
func (a *Core) rowOK(n *keyNode) bool { return n.ok == nil || n.ok(a) }

// areaKey runs key from the table of ar. The `?` list being open, `?` and
// `Esc` close it and do nothing else, and any other key closes it and goes on.
// handled is false when the key is not in the table: the caller decides what
// such a key does (the search window types it, a card closes and passes it
// on, the other places do nothing). A key in the table whose row is not
// usable now is handled and does nothing.
func (a *Core) areaKey(ar Area, key string) (effects []Effect, handled bool) {
	if a.keyHelp == ar {
		a.keyHelp = AreaNone
		if key == "?" || key == "esc" {
			return nil, true
		}
	}
	n := a.areaRow(areaTables[ar].rows, key)
	if n == nil {
		return nil, false
	}
	if !a.rowOK(n) {
		return nil, true
	}
	return n.run(a), true
}

// areaItems is the rows of ar usable now, as the list shows them.
func (a *Core) areaItems(ar Area) []KeyItem {
	var items []KeyItem
	for i := range areaTables[ar].rows {
		if n := &areaTables[ar].rows[i]; a.rowOK(n) {
			items = append(items, KeyItem{Key: n.key, Label: n.label})
		}
	}
	return items
}

// activeArea is the place that gets the next key, as HandleKey routes it, or
// AreaNone when that is not a place with its own keys.
func (a *Core) activeArea() Area {
	switch {
	case a.Search.Open:
		return AreaSearch
	case a.Pal.Open || a.Composer != nil || a.Confirm != nil:
		return AreaNone
	case a.props.Len() > 0:
		return AreaProposal
	case a.Ctx != nil || a.CmdOpen || a.InResizeMode() || a.changesSpace:
		return AreaNone
	case a.Card != nil && !a.Card.ByPointer:
		return AreaCard
	}
	switch a.Focus {
	case FocusExplorer:
		return AreaTree
	case FocusChanges:
		return AreaChanges
	case FocusAgent:
		return AreaSuggest
	}
	if a.tourHasKeys() {
		return AreaTour
	}
	return AreaNone
}

// KeyHelp is the `?` list of the place that has the keys: its heading and the
// rows usable now. ok is false when no list is open, or when the place that
// opened it no longer has the keys.
func (a *Core) KeyHelp() (title msg.Msg, items []KeyItem, ok bool) {
	ar := a.activeArea()
	if a.keyHelp == AreaNone || a.keyHelp != ar || a.InSpaceTree() {
		return msg.Msg{}, nil, false
	}
	return msg.T(areaTables[ar].title), a.areaItems(ar), true
}

// searchToggles is the labels of the rows of the search window that switch
// its toggles, in the order of its toggles line. That line shows their keys
// beside the toggles, so the foot leaves them out.
var searchToggles = []string{"areakey.search.case", "areakey.search.word", "areakey.search.regex", "areakey.search.preserve"}

// SearchKeys is the keys of the search window usable now, in the order of its
// foot, without those of the toggles (SearchToggleKeys).
func (a *Core) SearchKeys() []KeyItem {
	var out []KeyItem
	for _, it := range a.areaItems(AreaSearch) {
		if !slices.Contains(searchToggles, it.Label) {
			out = append(out, it)
		}
	}
	return out
}

// SearchToggleKeys is the keys of the toggles of the search window (match
// case, whole word, regex, preserve case), from its table.
func SearchToggleKeys() []string {
	out := make([]string, len(searchToggles))
	for _, n := range areaTables[AreaSearch].rows {
		if i := slices.Index(searchToggles, n.label); i >= 0 {
			out[i] = n.key
		}
	}
	return out
}

// KeyName is how a list shows key: "ctrl+d" is "Ctrl+D", "enter" is "Enter",
// and a character stays as it is.
func KeyName(key string) string {
	if utf8.RuneCountInString(key) == 1 {
		return key
	}
	parts := strings.Split(key, "+")
	for i, p := range parts {
		switch {
		case p == "pgup":
			parts[i] = "PgUp"
		case p == "pgdown":
			parts[i] = "PgDn"
		case p == "delete":
			parts[i] = "Del"
		case p == "up":
			parts[i] = "↑"
		case p == "down":
			parts[i] = "↓"
		case p == "left":
			parts[i] = "←"
		case p == "right":
			parts[i] = "→"
		case utf8.RuneCountInString(p) == 1:
			parts[i] = strings.ToUpper(p)
		default:
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "+")
}

// ---- rows that are more than a call ----

// treeOpen is Enter in the file tree: open the file and go to the editor, or
// open or close the folder.
func (a *Core) treeOpen() []Effect {
	n := a.Explorer.selected()
	switch {
	case n == nil:
	case n.isDir:
		a.Explorer.Toggle(n)
	case a.OpenFile(n.Path):
		return a.SetFocus(FocusEditor)
	}
	return nil
}

// treePeek is l in the file tree: show the file in the transient tab and stay
// in the tree, or expand the folder.
func (a *Core) treePeek() []Effect {
	n := a.Explorer.selected()
	switch {
	case n == nil:
	case n.isDir:
		if !n.expanded {
			a.Explorer.Toggle(n)
		}
	default:
		a.openTransient(n.Path)
	}
	return nil
}

// treeCopyPath is y / Y in the file tree.
func (a *Core) treeCopyPath(abs bool) []Effect {
	if n := a.Explorer.selected(); n != nil {
		a.copyPath(n.Path, abs)
	}
	return nil
}

// treeNext is Tab in the file tree: CHANGES when it is shown, else the editor.
func (a *Core) treeNext() []Effect {
	if a.ChangesListShown() {
		return a.SetFocus(FocusChanges)
	}
	if len(a.Tabs) > 0 {
		return a.SetFocus(FocusEditor)
	}
	return nil
}

// changesOpen is Enter in CHANGES: open the file, or open or close the folder.
func (a *Core) changesOpen() []Effect {
	g := &a.Gd
	if g.selDir != "" {
		g.setFolder(g.selRow(), g.closed[g.selDir])
	} else if f := g.File(); f != nil {
		return a.OpenChange(f)
	}
	return nil
}

// changesPeek is l in CHANGES: open the file, or expand the folder.
func (a *Core) changesPeek() []Effect {
	g := &a.Gd
	if g.selDir != "" {
		g.setFolder(g.selRow(), true)
	} else if f := g.File(); f != nil {
		return a.OpenChange(f)
	}
	return nil
}

// changesParent is h in CHANGES: collapse the folder, or go to the parent.
func (a *Core) changesParent() []Effect {
	g := &a.Gd
	if len(g.Rows) == 0 {
		return nil
	}
	r := g.selRow()
	if g.selDir != "" && !g.closed[g.selDir] {
		g.setFolder(r, false)
	} else if p := g.parentRow(r); p >= 0 {
		g.selectRow(p)
	}
	return nil
}
