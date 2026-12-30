package state

import (
	"slices"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The keys of a place (the file tree, CHANGES, a review card, an agent's
// proposed change, the search window, the find box) work only while that
// place has them. Each place has one table of keyNode, the same rows as the
// Space tree: the keys it accepts and its `?` list both come from that table,
// so a row added here is listed and works, and a key that is not here is not
// the place's.

// areaTable is the table of a place: the heading of its `?` list and its rows.
type areaTable struct {
	title dict.Sentence
	rows  []keyNode
}

// areaTables is the table of every place. Like spaceTree it is built in init,
// because its leaves reach code that reads it.
var areaTables map[regions.Area]areaTable

func init() { areaTables = buildAreaTables() }

// helpRow is the `?` row of the table of ar: it opens the list (the list
// being open, `?` closes it before the table is read).
func helpRow(ar regions.Area) keyNode {
	return keyNode{
		key:   "?",
		label: dict.Dict.KeyHelp,
		run:   func(a *State) []Effect { a.regions.OpenHelp(ar); return nil },
		also:  nil,
		when:  0,
		ok:    nil,
		cmd:   "",
		ex:    "",
		rows:  nil,
		title: nil,
	}
}

// The rows that are the same in several places.
var (
	spaceRow = keyNode{
		key:   "space",
		label: dict.Dict.KeySpace,
		run:   func(a *State) []Effect { a.editKeys.EnterSpace(""); return nil },
		also:  nil,
		when:  0,
		ok:    nil,
		cmd:   "",
		ex:    "",
		rows:  nil,
		title: nil,
	}
)

func buildAreaTables() map[regions.Area]areaTable {
	return map[regions.Area]areaTable{
		regions.AreaTree:     treeTable(),
		regions.AreaChanges:  changesTable(),
		regions.AreaCard:     cardTable(),
		regions.AreaProposal: proposalTable(),
		regions.AreaSearch:   searchTable(),
		regions.AreaFind:     findTable(),
		regions.AreaTour:     tourTable(),
	}
}

// treeTable is the table of the file tree.
func treeTable() areaTable {
	e := func(a *State) *explorer.Tree { return a.explorer }
	half := func(a *State) int { return (a.regions.Sizes().ScreenH - 3) / 2 }
	return areaTable{title: dict.Dict.KeyTreeTitle, rows: []keyNode{
		{
			key:   "j",
			also:  []string{"down"},
			label: dict.Dict.KeyDown,
			run:   func(a *State) []Effect { e(a).Down(1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "k",
			also:  []string{"up"},
			label: dict.Dict.KeyUp,
			run:   func(a *State) []Effect { e(a).Up(1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "ctrl+d",
			also:  []string{"pgdown"},
			label: dict.Dict.KeyHalfDown,
			run:   func(a *State) []Effect { e(a).Down(half(a)); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "ctrl+u",
			also:  []string{"pgup"},
			label: dict.Dict.KeyHalfUp,
			run:   func(a *State) []Effect { e(a).Up(half(a)); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "g",
			also:  []string{"home"},
			label: dict.Dict.KeyTop,
			run:   func(a *State) []Effect { e(a).Top(); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "G",
			also:  []string{"end"},
			label: dict.Dict.KeyBottom,
			run:   func(a *State) []Effect { e(a).Bottom(); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "enter",
			also:  []string{"o"},
			label: dict.Dict.KeyTreeOpen,
			run:   func(a *State) []Effect { return a.explored(e(a).OpenSelected()) },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "l",
			also:  []string{"right"},
			label: dict.Dict.KeyTreePeek,
			run:   func(a *State) []Effect { return a.explored(e(a).PeekSelected()) },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "h",
			also:  []string{"left"},
			label: dict.Dict.KeyTreeParent,
			run:   func(a *State) []Effect { e(a).CollapseOrParent(); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "a",
			also:  []string{"n"},
			label: dict.Dict.KeyTreeNewFile,
			run:   func(a *State) []Effect { return a.explored(e(a).NewFileHere()) },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "A",
			also:  []string{"N"},
			label: dict.Dict.KeyTreeNewFolder,
			run:   func(a *State) []Effect { return a.explored(e(a).NewFolderHere()) },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "r",
			label: dict.Dict.KeyTreeRename,
			run:   func(a *State) []Effect { return a.explored(e(a).Rename()) },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "d",
			also:  []string{"delete"},
			label: dict.Dict.KeyTreeDelete,
			run:   func(a *State) []Effect { return a.explored(e(a).Delete()) },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "y",
			label: dict.Dict.KeyTreeCopyRel,
			run:   func(a *State) []Effect { return a.treeCopyPath(false) },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "Y",
			label: dict.Dict.KeyTreeCopyAbs,
			run:   func(a *State) []Effect { return a.treeCopyPath(true) },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "R",
			label: dict.Dict.KeyTreeRefresh,
			run:   func(a *State) []Effect { e(a).Refresh(); a.status.Info(msg.T(dict.Dict.TreeRefreshed)); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "tab",
			label: dict.Dict.KeyTreeNext,
			run:   (*State).treeNext,
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{key: "esc", also: []string{"q"}, label: dict.Dict.KeyToEditor, run: func(a *State) []Effect {
			if len(a.desk.All()) > 0 {
				return a.SetFocus(regions.FocusEditor)
			}
			return nil
		},
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		spaceRow, helpRow(regions.AreaTree),
	}}
}

// changesTable is the table of CHANGES.
func changesTable() areaTable {
	return areaTable{title: dict.Dict.KeyChangesTitle, rows: []keyNode{
		{
			key:   "j",
			also:  []string{"down"},
			label: dict.Dict.KeyDown,
			run:   func(a *State) []Effect { a.desk.Diff().Move(1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "k",
			also:  []string{"up"},
			label: dict.Dict.KeyUp,
			run:   func(a *State) []Effect { a.desk.Diff().Move(-1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "g",
			also:  []string{"home"},
			label: dict.Dict.KeyTop,
			run:   func(a *State) []Effect { a.desk.Diff().Move(-len(a.desk.Diff().Rows())); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "G",
			also:  []string{"end"},
			label: dict.Dict.KeyBottom,
			run:   func(a *State) []Effect { a.desk.Diff().Move(len(a.desk.Diff().Rows())); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "enter",
			also:  []string{"o"},
			label: dict.Dict.KeyChangesOpen,
			run:   func(a *State) []Effect { return a.diffDid(a.desk.Diff().Enter()) },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "l",
			also:  []string{"right"},
			label: dict.Dict.KeyChangesPeek,
			run:   func(a *State) []Effect { return a.diffDid(a.desk.Diff().Peek()) },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "h",
			also:  []string{"left"},
			label: dict.Dict.KeyTreeParent,
			run:   func(a *State) []Effect { a.desk.Diff().Parent(); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "s",
			label: dict.Dict.KeyChangesSplit,
			run:   func(a *State) []Effect { a.toggleSplit(); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "x",
			label: dict.Dict.SpaceDiffCycle,
			run:   (*State).CycleSides,
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{key: "r", also: []string{"R"}, label: dict.Dict.KeyChangesReload, run: func(a *State) []Effect {
			if a.desk.Diff().Base() == gitdiff.BasePR && a.desk.Diff().Pr() != nil {
				return a.pullDid(a.pulls.Refresh(&a.desk))
			}
			return a.ReloadChanges()
		},
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "tab",
			label: dict.Dict.KeyChangesTree,
			run:   func(a *State) []Effect { return a.SetFocus(regions.FocusExplorer) },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{key: "esc", also: []string{"q"}, label: dict.Dict.KeyToEditor, run: func(a *State) []Effect {
			if len(a.desk.All()) > 0 {
				return a.SetFocus(regions.FocusEditor)
			}
			return a.SetFocus(regions.FocusExplorer)
		},
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		spaceRow, helpRow(regions.AreaChanges),
	}}
}

// cardTable is the table of a review card.
func cardTable() areaTable {
	pending := func(a *State) bool { return a.review().Card().Thread().Pending }
	return areaTable{title: dict.Dict.KeyCardTitle, rows: []keyNode{
		{
			key:   "j",
			also:  []string{"down"},
			label: dict.Dict.KeyScrollDown,
			run:   func(a *State) []Effect { a.review().Card().ScrollBy(1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "k",
			also:  []string{"up"},
			label: dict.Dict.KeyScrollUp,
			run:   func(a *State) []Effect { a.review().Card().ScrollBy(-1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "ctrl+d",
			also:  []string{"pgdown"},
			label: dict.Dict.KeyScrollDown5,
			run:   func(a *State) []Effect { a.review().Card().ScrollBy(5); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "ctrl+u",
			also:  []string{"pgup"},
			label: dict.Dict.KeyScrollUp5,
			run:   func(a *State) []Effect { a.review().Card().ScrollBy(-5); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "enter",
			label: dict.Dict.KeyCardGoTo,
			run:   func(a *State) []Effect { return a.reviewed(a.review().GotoThread()) },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		// A key with two meanings has a row for each, and ok picks the one that
		// is usable now.
		{
			key:   "r",
			label: dict.Dict.KeyCardEdit,
			ok:    pending,
			run:   func(a *State) []Effect { return a.pullDid(a.pulls.EditCard(&a.desk)) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "r",
			label: dict.Dict.KeyCardReply,
			ok:    func(a *State) bool { return !pending(a) },
			run:   func(a *State) []Effect { return a.reviewed(a.review().ReplyCard()) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "x",
			label: dict.Dict.KeyCardDelete,
			ok:    pending,
			run:   func(a *State) []Effect { return a.reviewed(a.review().DeleteCard()) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "x",
			label: dict.Dict.KeyCardResolve,
			ok:    func(a *State) bool { return !pending(a) && !a.review().Card().Thread().Resolved },
			run:   func(a *State) []Effect { return a.reviewed(a.review().ResolveCard()) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "x",
			label: dict.Dict.KeyCardReopen,
			ok:    func(a *State) bool { return !pending(a) && a.review().Card().Thread().Resolved },
			run:   func(a *State) []Effect { return a.reviewed(a.review().ResolveCard()) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "s",
			label: dict.Dict.KeyCardApply,
			ok:    func(a *State) bool { return !pending(a) && review.Suggestion(a.review().Card().Thread()) != nil },
			run:   func(a *State) []Effect { return a.pullDid(a.pulls.ApplyCard(&a.desk)) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "esc",
			also:  []string{"q"},
			label: dict.Dict.KeyCardClose,
			run:   func(a *State) []Effect { a.review().CloseCard(); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		helpRow(regions.AreaCard),
	}}
}

// proposalTable is the table of a change an agent proposes.
func proposalTable() areaTable {
	return areaTable{title: dict.Dict.KeyProposalTitle, rows: []keyNode{
		{
			key:   "y",
			label: dict.Dict.KeyProposalAccept,
			run:   func(a *State) []Effect { return a.linkDid(a.link.Accept()) },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "n",
			also:  []string{"esc", "ctrl+c", "q"},
			label: dict.Dict.KeyProposalReject,
			run:   func(a *State) []Effect { return a.linkDid(a.link.Reject()) },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "j",
			also:  []string{"down", "ctrl+d", "pgdown"},
			label: dict.Dict.KeyScrollDown,
			run:   func(a *State) []Effect { a.link.Proposals().Scroll(1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "k",
			also:  []string{"up", "ctrl+u", "pgup"},
			label: dict.Dict.KeyScrollUp,
			run:   func(a *State) []Effect { a.link.Proposals().Scroll(-1); return nil },
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		helpRow(regions.AreaProposal),
	}}
}

// inSearch is the run of a key that does do in the search window.
func inSearch(do func(*search.Panel) []search.Outcome) func(*State) []Effect {
	return func(a *State) []Effect { return a.searched(do(a.search)) }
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
	row := func(key string, also []string, label dict.Sentence, ok func(a *State) bool, run func(a *State) []Effect) keyNode {
		return keyNode{key: key, also: also, label: label, run: run, ok: ok, when: 0, cmd: "", ex: "", rows: nil, title: nil}
	}
	return bothSearches{
		close:       row("esc", []string{"ctrl+c"}, dict.Dict.KeySearchClose, nil, does.close),
		toggleCase:  row("alt+c", nil, dict.Dict.KeySearchCase, nil, does.toggleCase),
		toggleWord:  row("alt+w", nil, dict.Dict.KeySearchWord, nil, does.toggleWord),
		toggleRegex: row("alt+r", nil, dict.Dict.KeySearchRegex, nil, does.toggleRegex),
		down:        row("down", []string{"ctrl+j"}, dict.Dict.KeyDown, does.canMove, does.down),
		up:          row("up", []string{"ctrl+k"}, dict.Dict.KeyUp, does.canMove, does.up),
	}
}

// findTable is the table of the find box, which types every other key too.
func findTable() areaTable {
	both := searchKeys(searchDoes{
		close:       func(a *State) []Effect { a.find.Cancel(); return nil },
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
			label: dict.Dict.KeyFindGo,
			run:   inFind((*find.Box).Decide),
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		both.close,
	},
		title: nil,
	}
}

// searchTable is the table of the search window. The search window types every
// other key into its fields, so it has no `?` row; the order is the order of
// its foot, which drops the last rows that do not fit.
func searchTable() areaTable {
	hasHit := func(a *State) bool { return a.search.Cur() != nil }
	both := searchKeys(searchDoes{
		close:       func(a *State) []Effect { a.search.Close(); return nil },
		toggleCase:  inSearch((*search.Panel).ToggleCase),
		toggleWord:  inSearch((*search.Panel).ToggleWord),
		toggleRegex: inSearch((*search.Panel).ToggleRegex),
		canMove:     hasHit,
		down:        func(a *State) []Effect { a.search.Move(1); return nil },
		up:          func(a *State) []Effect { a.search.Move(-1); return nil },
	})
	return areaTable{rows: []keyNode{
		{
			key:   "enter",
			label: dict.Dict.KeySearchOpen,
			ok:    hasHit,
			run:   inSearch((*search.Panel).Choose),
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "tab",
			label: dict.Dict.KeySearchNext,
			run:   func(a *State) []Effect { a.search.FocusField(a.search.Field() + 1); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		both.close,
		{
			key:   "alt+1",
			label: dict.Dict.KeySearchReplaceOne,
			run:   inSearch((*search.Panel).ReplaceOne),
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "alt+enter",
			label: dict.Dict.KeySearchReplaceAll,
			run:   inSearch((*search.Panel).ReplaceAll),
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "ctrl+x",
			also:  []string{"alt+x"},
			label: dict.Dict.KeySearchExclude,
			ok:    hasHit,
			run:   func(a *State) []Effect { a.search.ToggleSkip(); return nil },
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		both.toggleCase,
		both.toggleWord,
		both.toggleRegex,
		{
			key:   "alt+p",
			label: dict.Dict.KeySearchPreserve,
			run:   inSearch((*search.Panel).ToggleKeepCase),
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "shift+tab",
			label: dict.Dict.KeySearchPrev,
			run:   func(a *State) []Effect { a.search.FocusField(a.search.Field() - 1); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		both.down,
		both.up,
		{
			key:   "pgdown",
			label: dict.Dict.KeyPageDown,
			ok:    hasHit,
			run:   func(a *State) []Effect { a.search.Page(1); return nil },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "pgup",
			label: dict.Dict.KeyPageUp,
			ok:    hasHit,
			run:   func(a *State) []Effect { a.search.Page(-1); return nil },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
	},
		title: nil,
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
func (a *State) areaKey(ar regions.Area, key string) (effects []Effect, handled bool) {
	if a.regions.Help() == ar {
		a.regions.CloseHelp()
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
func (a *State) areaItems(ar regions.Area) []shape.KeyItem {
	var items []shape.KeyItem
	for i := range areaTables[ar].rows {
		if n := &areaTables[ar].rows[i]; a.rowOK(n) {
			items = append(items, shape.KeyItem{Key: n.key, Label: n.label, Group: false})
		}
	}
	return items
}

// activeArea is the place that gets the next key, as HandleKey routes it, or
// AreaNone when that is not a place with its own keys.
func (a *State) activeArea() regions.Area {
	if a.ask.Leaving() {
		return regions.AreaNone
	}
	switch a.takerInside() {
	case takerSearch:
		return regions.AreaSearch
	case takerProposal:
		return regions.AreaProposal
	case takerFind:
		return regions.AreaFind
	case takerLeaving, takerTrust, takerPalette, takerComposer, takerConfirm, takerContext, takerCmdline, takerResizeMode:
		return regions.AreaNone
	case takerNone:
		// the place with the focus, after the switch
	}
	if a.review().CardTakesKeys() {
		return regions.AreaCard
	}
	switch a.regions.Focus() {
	case regions.FocusExplorer:
		return regions.AreaTree
	case regions.FocusChanges:
		return regions.AreaChanges
	case regions.FocusEditor, regions.FocusTerminal:
		// decided after the switch
	}
	if a.tourHasKeys() {
		return regions.AreaTour
	}
	return regions.AreaNone
}

// KeyHelp is the `?` list of the place that has the keys: its heading and the
// rows usable now. ok is false when no list is open, or when the place that
// opened it no longer has the keys.
func (a *State) KeyHelp() (title msg.Msg, items []shape.KeyItem, ok bool) {
	ar := a.activeArea()
	if a.regions.Help() == regions.AreaNone || a.regions.Help() != ar || a.editKeys.InSpaceTree() {
		return msg.S(""), nil, false
	}
	return msg.T(areaTables[ar].title), a.areaItems(ar), true
}

// searchSigns is the signs of the conditions of the two searches, by the keys of the
// rows that switch them. The line of the conditions shows their keys, so the foot of the
// search window leaves them out.
var searchSigns = map[string]dict.Sentence{
	"alt+c": dict.Dict.SearchSignCase,
	"alt+w": dict.Dict.SearchSignWord,
	"alt+r": dict.Dict.SearchSignRegex,
	"alt+p": dict.Dict.SearchSignPreserve,
}

// SearchKeys is the keys of the search window usable now, in the order of its
// foot, without those of the conditions (toggleRows).
func (a *State) SearchKeys() []shape.KeyItem {
	var out []shape.KeyItem
	for _, it := range a.areaItems(regions.AreaSearch) {
		if _, toggle := searchSigns[it.Key]; !toggle {
			out = append(out, it)
		}
	}
	return out
}

// toggleRows is the rows of ar, one of the two searches, that switch its conditions.
func toggleRows(ar regions.Area) []keyNode {
	var out []keyNode
	for _, n := range areaTables[ar].rows {
		if _, toggle := searchSigns[n.key]; toggle {
			out = append(out, n)
		}
	}
	return out
}

// toggleKeys is toggleRows with whether each condition is on.
func toggleKeys(ar regions.Area, on ...bool) []shape.ToggleKey {
	out := make([]shape.ToggleKey, len(on))
	for i, n := range toggleRows(ar) {
		out[i] = shape.ToggleKey{Key: n.key, Sign: searchSigns[n.key], Label: n.label, On: on[i]}
	}
	return out
}

// ---- rows that are more than a call ----

// treeCopyPath is y / Y in the file tree.
func (a *State) treeCopyPath(abs bool) []Effect {
	if n := a.explorer.Selected(); n != nil {
		a.copyPath(n.Path, abs)
	}
	return nil
}

// treeNext is Tab in the file tree: CHANGES when it is shown, else the editor.
func (a *State) treeNext() []Effect {
	if a.desk.Diff().On() {
		return a.SetFocus(regions.FocusChanges)
	}
	if len(a.desk.All()) > 0 {
		return a.SetFocus(regions.FocusEditor)
	}
	return nil
}

// tourTable is the table of the tour, while it has the keys (tourHasKeys).
func tourTable() areaTable {
	last := func(a *State) bool { return a.link.Agent().Tour().Last() }
	return areaTable{title: dict.Dict.KeyTourTitle, rows: []keyNode{
		{
			key:   "n",
			label: dict.Dict.KeyTourNext,
			ok:    func(a *State) bool { return !last(a) },
			run:   func(a *State) []Effect { return a.stepTour(1) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "n",
			label: dict.Dict.KeyTourEnd,
			ok:    last,
			run:   func(a *State) []Effect { a.link.Agent().EndTour(); return nil },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "p",
			label: dict.Dict.KeyTourPrev,
			ok:    func(a *State) bool { return a.link.Agent().Tour().At > 0 },
			run:   func(a *State) []Effect { return a.stepTour(-1) },
			also:  nil,
			when:  0,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "q",
			label: dict.Dict.KeyTourEnd,
			run:   func(a *State) []Effect { a.link.Agent().EndTour(); return nil },
			also:  nil,
			when:  0,
			ok:    nil,
			cmd:   "",
			ex:    "",
			rows:  nil,
			title: nil,
		},
		helpRow(regions.AreaTour),
	}}
}
