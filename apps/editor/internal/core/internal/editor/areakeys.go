package editor

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
)

// The keys of a place (the file tree, CHANGES, a review card, an agent's
// proposed change, the search window, the find box) work only while that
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
	AreaFind          // the find box (the same)
	AreaTour          // a tour (shj tour), while the editor has the keys in Normal mode
)

// Areas is every place with its own keys.
func Areas() []Area {
	return []Area{AreaTree, AreaChanges, AreaCard, AreaProposal, AreaSearch, AreaFind, AreaTour}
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
		run:   func(a *State) []Effect { a.keyHelp = ar; return nil },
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
		run:   func(a *State) []Effect { a.EditKeys.Pending = " "; return nil },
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
		AreaFind:     findTable(),
		AreaTour:     tourTable(),
	}
}

// treeTable is the table of the file tree.
func treeTable() areaTable {
	e := func(a *State) *explorer.Tree { return a.Explorer }
	half := func(a *State) int { return (a.ScreenH() - 3) / 2 }
	return areaTable{title: "areakey.tree.title", rows: []keyNode{
		{
			key:   "j",
			also:  []string{"down"},
			label: "areakey.down",
			run:   func(a *State) []Effect { e(a).Down(1); return nil },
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
			run:   func(a *State) []Effect { e(a).Up(1); return nil },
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
			run:   func(a *State) []Effect { e(a).Down(half(a)); return nil },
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
			run:   func(a *State) []Effect { e(a).Up(half(a)); return nil },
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
			run:   func(a *State) []Effect { e(a).Top(); return nil },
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
			run:   func(a *State) []Effect { e(a).Bottom(); return nil },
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
			run:   func(a *State) []Effect { return a.explored(e(a).OpenSelected()) },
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
			run:   func(a *State) []Effect { return a.explored(e(a).PeekSelected()) },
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
			run:   func(a *State) []Effect { e(a).CollapseOrParent(); return nil },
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
			run:   func(a *State) []Effect { return a.explored(e(a).NewFileHere()) },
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
			run:   func(a *State) []Effect { return a.explored(e(a).NewFolderHere()) },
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
			run:   func(a *State) []Effect { return a.explored(e(a).Rename()) },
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
			run:   func(a *State) []Effect { return a.explored(e(a).Delete()) },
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
			run:   func(a *State) []Effect { return a.treeCopyPath(false) },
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
			run:   func(a *State) []Effect { return a.treeCopyPath(true) },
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
			run:   func(a *State) []Effect { e(a).Refresh(); a.Status.InfoText(msg.T("app.treerefreshed")); return nil },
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
			run:   (*State).treeNext,
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{key: "esc", also: []string{"q"}, label: "areakey.toeditor", run: func(a *State) []Effect {
			if len(a.Tabs.All()) > 0 {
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
			run:   func(a *State) []Effect { a.Gd.Move(1); return nil },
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
			run:   func(a *State) []Effect { a.Gd.Move(-1); return nil },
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
			run:   func(a *State) []Effect { a.Gd.Move(-len(a.Gd.Rows)); return nil },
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
			run:   func(a *State) []Effect { a.Gd.Move(len(a.Gd.Rows)); return nil },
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
			run:   func(a *State) []Effect { return a.diffDid(a.Gd.Enter()) },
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
			run:   func(a *State) []Effect { return a.diffDid(a.Gd.Peek()) },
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
			run:   func(a *State) []Effect { a.Gd.Parent(); return nil },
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
			run:   func(a *State) []Effect { a.toggleSplit(); return nil },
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
			run:   (*State).CycleSides,
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{key: "r", also: []string{"R"}, label: "areakey.changes.reload", run: func(a *State) []Effect {
			if a.Gd.Base == gitdiff.BasePR && a.Gd.Pr != nil {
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
			run:   func(a *State) []Effect { return a.SetFocus(FocusExplorer) },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{key: "esc", also: []string{"q"}, label: "areakey.toeditor", run: func(a *State) []Effect {
			if len(a.Tabs.All()) > 0 {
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
	pending := func(a *State) bool { return a.Review.Card.Thread.Pending }
	return areaTable{title: "areakey.card.title", rows: []keyNode{
		{
			key:   "j",
			also:  []string{"down"},
			label: "areakey.scrolldown",
			run:   func(a *State) []Effect { a.Review.Card.ScrollBy(1); return nil },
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
			run:   func(a *State) []Effect { a.Review.Card.ScrollBy(-1); return nil },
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
			run:   func(a *State) []Effect { a.Review.Card.ScrollBy(5); return nil },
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
			run:   func(a *State) []Effect { a.Review.Card.ScrollBy(-5); return nil },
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
			run:   func(a *State) []Effect { return a.reviewed(a.Review.GotoThread()) },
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
			run:   (*State).cardEdit,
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
			ok:    func(a *State) bool { return !pending(a) },
			run:   func(a *State) []Effect { return a.reviewed(a.Review.ReplyCard()) },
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
			run:   func(a *State) []Effect { return a.reviewed(a.Review.DeleteCard()) },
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
			ok:    func(a *State) bool { return !pending(a) && !a.Review.Card.Thread.Resolved },
			run:   func(a *State) []Effect { return a.reviewed(a.Review.ResolveCard()) },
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
			ok:    func(a *State) bool { return !pending(a) && a.Review.Card.Thread.Resolved },
			run:   func(a *State) []Effect { return a.reviewed(a.Review.ResolveCard()) },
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
			ok:    func(a *State) bool { return !pending(a) && review.Suggestion(a.Review.Card.Thread) != nil },
			run:   (*State).cardApply,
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
			run:   func(a *State) []Effect { a.Review.CloseCard(); return nil },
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
			key:   "y",
			label: "areakey.proposal.accept",
			run:   func(a *State) []Effect { a.decided(a.Proposals.Accept()); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "n",
			also:  []string{"esc", "ctrl+c", "q"},
			label: "areakey.proposal.reject",
			run:   func(a *State) []Effect { a.decided(a.Proposals.Reject()); return nil },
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
			run:   func(a *State) []Effect { a.Proposals.Scroll(1); return nil },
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
			run:   func(a *State) []Effect { a.Proposals.Scroll(-1); return nil },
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
func inSearch(do func(*search.Panel) []search.Outcome) func(*State) []Effect {
	return func(a *State) []Effect { return a.searched(do(a.Search)) }
}

// searchDoes is what the keys that both searches have do in one of them.
type searchDoes struct {
	close, toggleCase, toggleWord, toggleRegex, down, up func(a *State) []Effect
	canMove                                              func(a *State) bool
}

// bothSearches is the rows that the search window and the find box have both, so that
// the same key does the same in the two.
type bothSearches struct{ close, toggleCase, toggleWord, toggleRegex, down, up keyNode }

func searchKeys(does searchDoes) bothSearches {
	row := func(key string, also []string, label string, ok func(a *State) bool, run func(a *State) []Effect) keyNode {
		return keyNode{key: key, also: also, label: label, run: run, ok: ok, when: 0, cmd: "", ex: "", rows: nil, title: ""}
	}
	return bothSearches{
		close:       row("esc", []string{"ctrl+c"}, "areakey.search.close", nil, does.close),
		toggleCase:  row("alt+c", nil, "areakey.search.case", nil, does.toggleCase),
		toggleWord:  row("alt+w", nil, "areakey.search.word", nil, does.toggleWord),
		toggleRegex: row("alt+r", nil, "areakey.search.regex", nil, does.toggleRegex),
		down:        row("down", []string{"ctrl+j"}, "areakey.down", does.canMove, does.down),
		up:          row("up", []string{"ctrl+k"}, "areakey.up", does.canMove, does.up),
	}
}

// findTable is the table of the find box, which types every other key too.
func findTable() areaTable {
	both := searchKeys(searchDoes{
		close:       func(a *State) []Effect { a.Find.Cancel(); return nil },
		toggleCase:  inFind((*find.Box).ToggleCase),
		toggleWord:  inFind((*find.Box).ToggleWord),
		toggleRegex: inFind((*find.Box).ToggleRegex),
		canMove:     nil,
		down:        inFind(func(x *find.Box) []find.Outcome { return x.Move(1) }),
		up:          inFind(func(x *find.Box) []find.Outcome { return x.Move(-1) }),
	})
	return areaTable{rows: []keyNode{
		both.down, both.up,
		both.toggleCase, both.toggleWord, both.toggleRegex,
		{
			key:   "enter",
			label: "areakey.find.go",
			run:   inFind((*find.Box).Decide),
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		both.close,
	},
		title: "",
	}
}

// searchTable is the table of the search window. The search window types every
// other key into its fields, so it has no `?` row; the order is the order of
// its foot, which drops the last rows that do not fit.
func searchTable() areaTable {
	hasHit := func(a *State) bool { return a.Search.Cur() != nil }
	both := searchKeys(searchDoes{
		close:       func(a *State) []Effect { a.Search.Close(); return nil },
		toggleCase:  inSearch((*search.Panel).ToggleCase),
		toggleWord:  inSearch((*search.Panel).ToggleWord),
		toggleRegex: inSearch((*search.Panel).ToggleRegex),
		canMove:     hasHit,
		down:        func(a *State) []Effect { a.Search.Move(1); return nil },
		up:          func(a *State) []Effect { a.Search.Move(-1); return nil },
	})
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
			run:   func(a *State) []Effect { a.Search.FocusField(a.Search.Field + 1); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		both.close,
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
			run:   func(a *State) []Effect { a.Search.ToggleSkip(); return nil },
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		both.toggleCase,
		both.toggleWord,
		both.toggleRegex,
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
			run:   func(a *State) []Effect { a.Search.FocusField(a.Search.Field - 1); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: "",
		},
		both.down,
		both.up,
		{
			key:   "pgdown",
			label: "areakey.pagedown",
			ok:    hasHit,
			run:   func(a *State) []Effect { a.Search.Page(1); return nil },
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
			run:   func(a *State) []Effect { a.Search.Page(-1); return nil },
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
func (a *State) areaRow(rows []keyNode, key string) *keyNode {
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
func (a *State) rowOK(n *keyNode) bool { return n.ok == nil || n.ok(a) }

// areaKey runs key from the table of ar. The `?` list being open, `?` and
// `Esc` close it and do nothing else, and any other key closes it and goes on.
// handled is false when the key is not in the table: the caller decides what
// such a key does (the search window types it, a card closes and passes it
// on, the other places do nothing). A key in the table whose row is not
// usable now is handled and does nothing.
func (a *State) areaKey(ar Area, key string) (effects []Effect, handled bool) {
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
func (a *State) areaItems(ar Area) []KeyItem {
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
func (a *State) activeArea() Area {
	switch {
	case a.leaving != nil:
		return AreaNone
	case a.Search.Open:
		return AreaSearch
	case a.Pal.Open || a.Review.Composer != nil || a.Confirm != nil:
		return AreaNone
	case a.Proposals.Len() > 0:
		return AreaProposal
	case a.Agent.Context != nil || a.Cmd.Open || a.InResizeMode():
		return AreaNone
	case a.finding():
		return AreaFind
	case a.Review.Card != nil && !a.Review.Card.ByPointer:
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
func (a *State) KeyHelp() (title msg.Msg, items []KeyItem, ok bool) {
	ar := a.activeArea()
	if a.keyHelp == AreaNone || a.keyHelp != ar || a.EditKeys.InSpaceTree() {
		return msg.Msg{Key: "", Args: nil}, nil, false
	}
	return msg.T(areaTables[ar].title), a.areaItems(ar), true
}

// searchSigns is the signs of the conditions of the two searches, by the labels of the
// rows that switch them. The line of the conditions shows their keys, so the foot of the
// search window leaves them out.
var searchSigns = map[string]msg.Msg{
	"areakey.search.case":     msg.T("search.sign.case"),
	"areakey.search.word":     msg.T("search.sign.word"),
	"areakey.search.regex":    msg.T("search.sign.regex"),
	"areakey.search.preserve": msg.T("search.sign.preserve"),
}

// SearchKeys is the keys of the search window usable now, in the order of its
// foot, without those of the conditions (toggleRows).
func (a *State) SearchKeys() []KeyItem {
	var out []KeyItem
	for _, it := range a.areaItems(AreaSearch) {
		if _, toggle := searchSigns[it.Label]; !toggle {
			out = append(out, it)
		}
	}
	return out
}

// toggleRows is the rows of ar, one of the two searches, that switch its conditions.
func toggleRows(ar Area) []keyNode {
	var out []keyNode
	for _, n := range areaTables[ar].rows {
		if _, toggle := searchSigns[n.label]; toggle {
			out = append(out, n)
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

// treeCopyPath is y / Y in the file tree.
func (a *State) treeCopyPath(abs bool) []Effect {
	if n := a.Explorer.Selected(); n != nil {
		a.copyPath(n.Path, abs)
	}
	return nil
}

// treeNext is Tab in the file tree: CHANGES when it is shown, else the editor.
func (a *State) treeNext() []Effect {
	if a.Gd.On {
		return a.SetFocus(FocusChanges)
	}
	if len(a.Tabs.All()) > 0 {
		return a.SetFocus(FocusEditor)
	}
	return nil
}
