package core

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/search"
)

// The keys of a place (the file tree, CHANGES, a review card, an agent's
// proposed change, the search window) work only while that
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
	AreaProposal      // a change an agent proposes
	AreaSearch        // the search window (no `?` list: it shows its keys at its foot)
	AreaTour          // a tour (shj tour), while the editor has the keys in Normal mode
)

// Areas is every place with its own keys.
func Areas() []Area {
	return []Area{AreaTree, AreaChanges, AreaCard, AreaProposal, AreaSearch, AreaTour}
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
	return keyNode{
		key:   "?",
		label: "areakey.help",
		run:   func(a *Core) []Effect { a.keyHelp = ar; return nil },
		also:  nil,
		when:  0,
		ok:    nil,
		cmd:   "",
		ex:    "",
		rows:  nil,
		title: "",
	}
}

// The rows that are the same in several places.
var (
	spaceRow = keyNode{
		key:   "space",
		label: "areakey.space",
		run:   func(a *Core) []Effect { a.Helix.Pending = " "; return nil },
		also:  nil,
		when:  0,
		ok:    nil,
		cmd:   "",
		ex:    "",
		rows:  nil,
		title: "",
	}
)

func buildAreaTables() map[Area]areaTable {
	return map[Area]areaTable{
		AreaTree:     treeTable(),
		AreaChanges:  changesTable(),
		AreaCard:     cardTable(),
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
		{
			key:   "j",
			also:  []string{"down"},
			label: "areakey.down",
			run:   func(a *Core) []Effect { e(a).Sel = min(len(e(a).Flat)-1, e(a).Sel+1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "k",
			also:  []string{"up"},
			label: "areakey.up",
			run:   func(a *Core) []Effect { e(a).Sel = max(0, e(a).Sel-1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "ctrl+d",
			also:  []string{"pgdown"},
			label: "areakey.halfdown",
			run:   func(a *Core) []Effect { e(a).Sel = min(len(e(a).Flat)-1, e(a).Sel+half(a)); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "ctrl+u",
			also:  []string{"pgup"},
			label: "areakey.halfup",
			run:   func(a *Core) []Effect { e(a).Sel = max(0, e(a).Sel-half(a)); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "g",
			also:  []string{"home"},
			label: "areakey.top",
			run:   func(a *Core) []Effect { e(a).Sel = 0; return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "G",
			also:  []string{"end"},
			label: "areakey.bottom",
			run:   func(a *Core) []Effect { e(a).Sel = len(e(a).Flat) - 1; return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "enter",
			also:  []string{"o"},
			label: "areakey.tree.open",
			run:   (*Core).treeOpen,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "l",
			also:  []string{"right"},
			label: "areakey.tree.peek",
			run:   (*Core).treePeek,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "h",
			also:  []string{"left"},
			label: "areakey.tree.parent",
			run:   func(a *Core) []Effect { e(a).collapseOrParent(); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "a",
			also:  []string{"n"},
			label: "areakey.tree.newfile",
			run:   func(a *Core) []Effect { return a.newFileIn(e(a).targetDir()) },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "A",
			also:  []string{"N"},
			label: "areakey.tree.newfolder",
			run:   (*Core).newFolder,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "r",
			label: "areakey.tree.rename",
			run:   (*Core).renameFile,
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "d",
			also:  []string{"delete"},
			label: "areakey.tree.delete",
			run:   (*Core).deleteFile,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "y",
			label: "areakey.tree.copyrel",
			run:   func(a *Core) []Effect { return a.treeCopyPath(false) },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "Y",
			label: "areakey.tree.copyabs",
			run:   func(a *Core) []Effect { return a.treeCopyPath(true) },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "R",
			label: "areakey.tree.refresh",
			run:   func(a *Core) []Effect { e(a).Refresh(); a.Status.InfoText(msg.T("app.treerefreshed")); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "tab",
			label: "areakey.tree.next",
			run:   (*Core).treeNext,
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{key: "esc", also: []string{"q"}, label: "areakey.toeditor", run: func(a *Core) []Effect {
			if len(a.Tabs) > 0 {
				return a.SetFocus(FocusEditor)
			}
			return nil
		},
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		spaceRow, helpRow(AreaTree),
	}}
}

// changesTable is the table of CHANGES.
func changesTable() areaTable {
	return areaTable{title: "areakey.changes.title", rows: []keyNode{
		{
			key:   "j",
			also:  []string{"down"},
			label: "areakey.down",
			run:   func(a *Core) []Effect { a.Gd.Move(1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "k",
			also:  []string{"up"},
			label: "areakey.up",
			run:   func(a *Core) []Effect { a.Gd.Move(-1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "g",
			also:  []string{"home"},
			label: "areakey.top",
			run:   func(a *Core) []Effect { a.Gd.Move(-len(a.Gd.Rows)); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "G",
			also:  []string{"end"},
			label: "areakey.bottom",
			run:   func(a *Core) []Effect { a.Gd.Move(len(a.Gd.Rows)); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "enter",
			also:  []string{"o"},
			label: "areakey.changes.open",
			run:   (*Core).changesOpen,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "l",
			also:  []string{"right"},
			label: "areakey.changes.peek",
			run:   (*Core).changesPeek,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "h",
			also:  []string{"left"},
			label: "areakey.tree.parent",
			run:   func(a *Core) []Effect { return a.Gd.changesParent() },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "s",
			label: "areakey.changes.split",
			run:   func(a *Core) []Effect { a.ToggleSplit(); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "x",
			label: "space.diffcycle",
			run:   (*Core).CycleSides,
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{key: "r", also: []string{"R"}, label: "areakey.changes.reload", run: func(a *Core) []Effect {
			if a.Gd.Base == BasePR && a.Gd.Pr != nil {
				return a.ReloadPR()
			}
			return a.ReloadChanges()
		},
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "tab",
			label: "areakey.changes.tree",
			run:   func(a *Core) []Effect { return a.SetFocus(FocusExplorer) },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{key: "esc", also: []string{"q"}, label: "areakey.toeditor", run: func(a *Core) []Effect {
			if len(a.Tabs) > 0 {
				return a.SetFocus(FocusEditor)
			}
			return a.SetFocus(FocusExplorer)
		},
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		spaceRow, helpRow(AreaChanges),
	}}
}

// cardTable is the table of a review card.
func cardTable() areaTable {
	pending := func(a *Core) bool { return a.Card.Thread.Pending }
	return areaTable{title: "areakey.card.title", rows: []keyNode{
		{
			key:   "j",
			also:  []string{"down"},
			label: "areakey.scrolldown",
			run:   func(a *Core) []Effect { a.Card.scroll++; return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "k",
			also:  []string{"up"},
			label: "areakey.scrollup",
			run:   func(a *Core) []Effect { a.Card.scroll = max(0, a.Card.scroll-1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "ctrl+d",
			also:  []string{"pgdown"},
			label: "areakey.scrolldown5",
			run:   func(a *Core) []Effect { a.Card.scroll += 5; return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "ctrl+u",
			also:  []string{"pgup"},
			label: "areakey.scrollup5",
			run:   func(a *Core) []Effect { a.Card.scroll = max(0, a.Card.scroll-5); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "enter",
			label: "areakey.card.goto",
			run:   func(a *Core) []Effect { c := a.Card; a.Card = nil; return a.gotoThread(c) },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		// A key with two meanings has a row for each, and ok picks the one that
		// is usable now.
		{
			key:   "r",
			label: "areakey.card.edit",
			ok:    pending,
			run:   (*Core).cardEdit,
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "r",
			label: "areakey.card.reply",
			ok:    func(a *Core) bool { return !pending(a) },
			run:   (*Core).cardReply,
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "x",
			label: "areakey.card.delete",
			ok:    pending,
			run:   (*Core).cardDelete,
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "x",
			label: "areakey.card.resolve",
			ok:    func(a *Core) bool { return !pending(a) && !a.Card.Thread.Resolved },
			run:   (*Core).cardResolve,
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "x",
			label: "areakey.card.reopen",
			ok:    func(a *Core) bool { return !pending(a) && a.Card.Thread.Resolved },
			run:   (*Core).cardResolve,
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "s",
			label: "areakey.card.apply",
			ok:    func(a *Core) bool { return !pending(a) && suggestion(a.Card.Thread) != nil },
			run:   func(a *Core) []Effect { return a.applySuggestion(a.Card) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "esc",
			also:  []string{"q"},
			label: "areakey.card.close",
			run:   func(a *Core) []Effect { a.Card = nil; return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		helpRow(AreaCard),
	}}
}

// proposalTable is the table of a change an agent proposes.
func proposalTable() areaTable {
	return areaTable{title: "areakey.proposal.title", rows: []keyNode{
		{
			key:   "enter",
			also:  []string{"y"},
			label: "areakey.proposal.accept",
			run:   func(a *Core) []Effect { a.resolveProposal(a.IDE.PropView().ideProposal, true); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "esc",
			also:  []string{"ctrl+c", "n", "q"},
			label: "areakey.proposal.reject",
			run:   func(a *Core) []Effect { a.resolveProposal(a.IDE.PropView().ideProposal, false); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "j",
			also:  []string{"down", "ctrl+d", "pgdown"},
			label: "areakey.scrolldown",
			run:   func(a *Core) []Effect { a.IDE.PropView().Scroll++; return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "k",
			also:  []string{"up", "ctrl+u", "pgup"},
			label: "areakey.scrollup",
			run:   func(a *Core) []Effect { p := a.IDE.PropView(); p.Scroll = max(0, p.Scroll-1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		helpRow(AreaProposal),
	}}
}

// inSearch is the run of a key that does do in the search window.
func inSearch(do func(*search.Panel) []search.Outcome) func(*Core) []Effect {
	return func(a *Core) []Effect { return a.searched(do(a.Search)) }
}

// searchTable is the table of the search window. The search window types every
// other key into its fields, so it has no `?` row; the order is the order of
// its foot, which drops the last rows that do not fit.
func searchTable() areaTable {
	hasHit := func(a *Core) bool { return a.Search.Cur() != nil }
	return areaTable{rows: []keyNode{
		{
			key:   "enter",
			label: "areakey.search.open",
			ok:    hasHit,
			run:   inSearch((*search.Panel).Choose),
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "tab",
			label: "areakey.search.next",
			run:   func(a *Core) []Effect { a.Search.FocusField(a.Search.Field + 1); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "esc",
			also:  []string{"ctrl+c"},
			label: "areakey.search.close",
			run:   func(a *Core) []Effect { a.Search.Close(); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "alt+1",
			label: "areakey.search.replaceone",
			run:   inSearch((*search.Panel).ReplaceOne),
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "alt+enter",
			label: "areakey.search.replaceall",
			run:   inSearch((*search.Panel).ReplaceAll),
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "ctrl+x",
			also:  []string{"alt+x"},
			label: "areakey.search.exclude",
			ok:    hasHit,
			run:   func(a *Core) []Effect { a.Search.ToggleSkip(); return nil },
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "alt+c",
			label: "areakey.search.case",
			run:   inSearch((*search.Panel).ToggleCase),
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "alt+w",
			label: "areakey.search.word",
			run:   inSearch((*search.Panel).ToggleWord),
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "alt+r",
			label: "areakey.search.regex",
			run:   inSearch((*search.Panel).ToggleRegex),
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "alt+p",
			label: "areakey.search.preserve",
			run:   inSearch((*search.Panel).ToggleKeepCase),
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "shift+tab",
			label: "areakey.search.prev",
			run:   func(a *Core) []Effect { a.Search.FocusField(a.Search.Field - 1); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "down",
			also:  []string{"ctrl+j"},
			label: "areakey.down",
			ok:    hasHit,
			run:   func(a *Core) []Effect { a.Search.Move(1); return nil },
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "up",
			also:  []string{"ctrl+k"},
			label: "areakey.up",
			ok:    hasHit,
			run:   func(a *Core) []Effect { a.Search.Move(-1); return nil },
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "pgdown",
			label: "areakey.pagedown",
			ok:    hasHit,
			run:   func(a *Core) []Effect { a.Search.Page(1); return nil },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "pgup",
			label: "areakey.pageup",
			ok:    hasHit,
			run:   func(a *Core) []Effect { a.Search.Page(-1); return nil },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
	},
		title: "",
	}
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
			items = append(items, KeyItem{Key: n.key, Label: n.label, Group: false})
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
	case a.IDE.props.Len() > 0:
		return AreaProposal
	case a.Ctx != nil || a.Cmd.Open || a.InResizeMode() || a.GUI.changesSpace:
		return AreaNone
	case a.Card != nil && !a.Card.ByPointer:
		return AreaCard
	}
	switch a.Focus {
	case FocusExplorer:
		return AreaTree
	case FocusChanges:
		return AreaChanges
	case FocusEditor, FocusTerminal:
		// decided after the switch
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
	if a.keyHelp == AreaNone || a.keyHelp != ar || a.Helix.InSpaceTree() {
		return msg.Msg{Key: "", Args: nil}, nil, false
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
	if g.SelDir != "" {
		g.SetFolder(g.SelRow(), g.Closed[g.SelDir])
	} else if f := g.File(); f != nil {
		return a.OpenChange(f)
	}
	return nil
}

// changesPeek is l in CHANGES: open the file, or expand the folder.
func (a *Core) changesPeek() []Effect {
	g := &a.Gd
	if g.SelDir != "" {
		g.SetFolder(g.SelRow(), true)
	} else if f := g.File(); f != nil {
		return a.OpenChange(f)
	}
	return nil
}

// changesParent is h in CHANGES: collapse the folder, or go to the parent.
func (g *gitDiff) changesParent() []Effect {
	if len(g.Rows) == 0 {
		return nil
	}
	r := g.SelRow()
	if g.SelDir != "" && !g.Closed[g.SelDir] {
		g.SetFolder(r, false)
	} else if p := g.ParentRow(r); p >= 0 {
		g.SelectRow(p)
	}
	return nil
}
