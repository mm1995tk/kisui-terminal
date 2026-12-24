package core

import (
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/popup"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/feature/helix"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/port/clipboard"
)

// KeyItem is one row of a list of keys (the guide of the Space tree, the `?`
// list of a place, the foot of the search window): the key and the key of its
// translated label. Group is set on a group of the Space tree: its key waits
// for another key instead of running something, and the guide shows it apart
// from the leaves, as the leader guide of kisui-terminal does.
type KeyItem struct {
	Key, Label string
	Group      bool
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
	ok  func(a *Core) bool
	run func(a *Core) []Effect
	// cmd is the name of a leaf of the Space tree as a command that [keys.*]
	// of config.toml can bind (Helix's name when Helix has the operation). ex
	// is the ":" command that does the same, without the colon: an operation
	// that has one needs no name of its own, because ":" commands can be
	// bound already. Every leaf of the Space tree has a cmd or an ex.
	cmd   string
	ex    string
	rows  []keyNode
	title string // a group's heading
}

// spaceTree is the Space tree. It is built in init because its leaves reach
// code that reads it (the command palette runs Space v leaves through it).
var spaceTree []keyNode

func init() {
	spaceTree = buildSpaceTree()
	fillExRuns(spaceTree)
	registerSpaceCommands(spaceTree, nil)
}

// spaceCommands is the leaves of the Space tree as commands, by name.
var spaceCommands = map[string]func(a *Core) []Effect{}

func isSpaceCommand(name string) bool {
	_, ok := spaceCommands[name]
	return ok
}

// registerSpaceCommands makes each leaf with a cmd a command that config.toml
// can bind. The command does what the Space tree does for the leaf: it is
// usable under the same conditions (and those of its groups), and it acts on
// the file, not on the left side of diff mode (where one that edits is refused).
func registerSpaceCommands(rows []keyNode, groups []*keyNode) {
	for i := range rows {
		n := &rows[i]
		if n.rows != nil {
			registerSpaceCommands(n.rows, append(slices.Clone(groups), n))
			continue
		}
		if n.cmd == "" {
			continue
		}
		if helix.IsCommand(n.cmd) || isSpaceCommand(n.cmd) {
			panic("duplicate command name " + n.cmd)
		}
		chain := slices.Clone(groups)
		spaceCommands[n.cmd] = func(a *Core) []Effect {
			for _, g := range chain {
				if !a.usable(g) {
					return nil
				}
			}
			if !a.usable(n) {
				return nil
			}
			return n.run(a)
		}
	}
}

func buildSpaceTree() []keyNode {
	return []keyNode{
		{
			key:   "f",
			label: "space.openfile",
			cmd:   "file_picker",
			when:  inFull | notSingle,
			run:   func(a *Core) []Effect { return a.Pal.Show(a.Root, "") },
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: "",
		},
		{key: "b", label: "space.files", title: "space.files.title", when: inFull, rows: []keyNode{
			{
				key:   "b",
				label: "space.buffers",
				cmd:   "buffer_picker",
				when:  inFull | notSingle,
				run:   (*Core).BufferPicker,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "s",
				label: "space.save",
				ex:    "w",
				when:  inFull,
				run:   (*Core).save,
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "S",
				label: "space.saveall",
				ex:    "wa",
				when:  inFull,
				run:   (*Core).saveAll,
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "a",
				label: "space.saveas",
				cmd:   "save_as",
				when:  inFull,
				run:   (*Core).saveAs,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "n",
				label: "space.newfile",
				cmd:   "new_file",
				when:  inFull | notSingle,
				run:   (*Core).newFile,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "d",
				label: "space.close",
				ex:    "bc",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "o",
				label: "space.closeothers",
				ex:    "bco",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "D",
				label: "space.closeall",
				ex:    "bca",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "r",
				label: "space.reload",
				ex:    "reload",
				when:  inFull | textTab,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "y",
				label: "space.copyrel",
				ex:    "copy-rel",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "Y",
				label: "space.copyabs",
				ex:    "copy-abs",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{
			key:   "/",
			label: "space.grep",
			cmd:   "global_search",
			when:  inFull | notSingle,
			run:   func(a *Core) []Effect { return a.OpenSearch(FQuery) },
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "e",
			label: "app.pane.tree",
			cmd:   "focus_file_tree",
			when:  inFull | notSingle,
			run:   (*Core).spaceTreeFocus,
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "t",
			label: "app.pane.terminal",
			ex:    "sh",
			when:  inFull | notSingle,
			run:   (*Core).ToggleTerm,
			also:  nil,
			ok:    nil,
			cmd:   "",
			rows:  nil,
			title: "",
		},
		{
			key:   "m",
			label: "space.preview",
			ex:    "preview",
			when:  inFull,
			run:   (*Core).TogglePreview,
			also:  nil,
			ok:    nil,
			cmd:   "",
			rows:  nil,
			title: "",
		},
		{
			key:   "a",
			label: "space.sendagent",
			cmd:   "send_to_agent",
			when:  inFull | notSingle,
			run:   (*Core).SendContext,
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "y",
			label: "space.copy",
			cmd:   "yank_to_clipboard",
			when:  inFull | textTab,
			run:   (*Core).copySystem,
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "p",
			label: "space.pasteafter",
			cmd:   "paste_clipboard_after",
			when:  textTab,
			run:   func(a *Core) []Effect { return a.pasteSystem(true) },
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: "",
		},
		{
			key:   "P",
			label: "space.pastebefore",
			cmd:   "paste_clipboard_before",
			when:  textTab,
			run:   func(a *Core) []Effect { return a.pasteSystem(false) },
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: "",
		},
		{key: "l", label: "space.lsp", title: "space.lsp.title", when: inFull, rows: []keyNode{
			{
				key:   "r",
				label: "space.rename",
				cmd:   "rename_symbol",
				when:  textTab,
				run:   func(a *Core) []Effect { return a.rename(a.editTab()) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   ".",
				label: "lspui.codeactions",
				cmd:   "code_action",
				when:  textTab,
				run:   (*Core).codeAction,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "s",
				label: "space.symbols",
				cmd:   "symbol_picker",
				when:  textTab | notSingle,
				run:   (*Core).documentSymbols,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "S",
				label: "space.wsymbols",
				cmd:   "workspace_symbol_picker",
				when:  textTab,
				run:   (*Core).workspaceSymbols,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "d",
				label: "space.diagnostics",
				cmd:   "diagnostics_picker",
				when:  inFull | notSingle,
				run:   (*Core).diagnosticPicker,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "f",
				label: "space.format",
				ex:    "fmt",
				when:  textTab,
				run:   func(a *Core) []Effect { return a.formatNow() },
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "p",
				label: "space.signature",
				ex:    "signature",
				when:  textTab,
				run:   func(a *Core) []Effect { return a.signatureHelp(a.CurText(), true) },
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "R",
				label: "space.lsprestart",
				ex:    "lsp-restart",
				when:  inFull | notSingle,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{key: "k", label: "space.marks", title: "space.marks.title", when: notSingle, rows: []keyNode{
			{
				key:   "n",
				label: "space.marks.next",
				cmd:   "goto_next_mark",
				when:  notSingle,
				run:   func(a *Core) []Effect { return a.gotoMark(a.CurText(), 1) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "p",
				label: "space.marks.prev",
				cmd:   "goto_prev_mark",
				when:  notSingle,
				run:   func(a *Core) []Effect { return a.gotoMark(a.CurText(), -1) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "d",
				label: "space.marks.done",
				cmd:   "remove_mark",
				when:  textTab,
				run:   (*Core).removeMarkAtCursor,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "D",
				label: "space.marks.clearfile",
				cmd:   "remove_file_marks",
				when:  textTab,
				run:   (*Core).removeFileMarks,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "l",
				label: "space.marks.list",
				cmd:   "mark_picker",
				when:  notSingle,
				run:   (*Core).markPicker,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{key: "g", label: "space.diff", title: "space.diff.title", when: inFull | notSingle, rows: []keyNode{
			{
				key:   "q",
				label: "space.diffclose",
				ex:    "gd off",
				when:  inFull | diffMode,
				run:   (*Core).closeDiff,
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "p",
				label: "space.diffpr",
				cmd:   "toggle_diff_pr",
				when:  inFull,
				run:   func(a *Core) []Effect { return a.OpenDiff(BasePR) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "h",
				label: "space.diffhead",
				ex:    "gd",
				when:  inFull,
				run:   func(a *Core) []Effect { return a.OpenDiff(BaseHead) },
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "x",
				label: "space.diffcycle",
				ex:    "gd cycle",
				when:  inFull | diffMode,
				run:   (*Core).CycleSides,
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "c",
				label: "app.pane.changes",
				cmd:   "focus_changes",
				when:  inFull | diffMode,
				run:   (*Core).focusChangesList,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{key: "v", label: "space.review", title: "app.reviewhint", when: inFull | prShown | notSingle, rows: []keyNode{
			{
				key:   "c",
				label: "rv.item.comment",
				cmd:   "review_comment",
				when:  inFull,
				run:   (*Core).commentLines,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "C",
				label: "rv.item.filecomment",
				cmd:   "review_file_comment",
				when:  inFull,
				run:   (*Core).commentFile,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "t",
				label: "rv.item.thread",
				cmd:   "review_thread",
				when:  inFull,
				run:   (*Core).openThread,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "v",
				label: "rv.item.viewed",
				cmd:   "review_toggle_viewed",
				when:  inFull,
				run:   (*Core).toggleViewed,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "A",
				label: "rv.item.approve",
				cmd:   "review_approve",
				when:  inFull,
				run:   func(a *Core) []Effect { return a.startSubmit(review.Approve) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "R",
				label: "rv.item.request",
				cmd:   "review_request_changes",
				when:  inFull,
				run:   func(a *Core) []Effect { return a.startSubmit(review.RequestChanges) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "S",
				label: "rv.item.commentonly",
				cmd:   "review_comment_only",
				when:  inFull,
				run:   func(a *Core) []Effect { return a.startSubmit(review.CommentOnly) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "y",
				label: "rv.item.copyurl",
				cmd:   "copy_pr_url",
				when:  inFull,
				run:   (*Core).copyPRURL,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "o",
				label: "rv.item.openurl",
				cmd:   "open_pr_url",
				when:  inFull,
				run:   (*Core).openPRURL,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{key: "w", label: "space.window", title: "win.hint", when: inFull | notSingle, rows: []keyNode{
			{
				key:   "v",
				label: "win.item.split",
				ex:    "vsplit",
				also:  []string{"s"},
				when:  inFull,
				run:   (*Core).SplitOpen,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "h",
				label: "win.item.left",
				cmd:   "jump_view_left",
				also:  []string{"left"},
				when:  inFull,
				run:   func(a *Core) []Effect { return a.FocusPane(0) },
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "l",
				label: "win.item.right",
				cmd:   "jump_view_right",
				also:  []string{"right"},
				when:  inFull,
				run:   func(a *Core) []Effect { return a.FocusPane(1) },
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "w",
				label: "win.item.other",
				cmd:   "rotate_view",
				when:  inFull,
				run:   (*Core).focusOtherPane,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "q",
				label: "win.item.close",
				cmd:   "wclose",
				when:  inFull,
				run:   func(a *Core) []Effect { a.closeSplit(false); return nil },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "o",
				label: "win.item.only",
				ex:    "only",
				when:  inFull,
				run:   func(a *Core) []Effect { a.closeSplit(true); return nil },
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "r",
				label: "win.item.resize",
				cmd:   "resize_window",
				when:  inFull,
				run:   (*Core).StartResize,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
			{
				key:   "b",
				label: "win.item.sidebar",
				cmd:   "toggle_sidebar",
				when:  inFull,
				run:   func(a *Core) []Effect { a.ToggleSide(); return nil },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: "",
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{key: "o", label: "space.settings", title: "space.settings.title", when: inFull, rows: []keyNode{
			{
				key:   "t",
				label: "space.theme",
				ex:    "theme",
				when:  inFull,
				run:   (*Core).themePicker,
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "r",
				label: "space.configreload",
				ex:    "config-reload",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "f",
				label: "space.trust",
				ex:    "trust",
				when:  inFull | notSingle,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{key: "q", label: "space.quit", title: "space.quit.title", when: inFull, rows: []keyNode{
			{
				key:   "q",
				label: "space.quit.quit",
				ex:    "q",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "Q",
				label: "space.quit.force",
				ex:    "q!",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
			{
				key:   "w",
				label: "space.quit.saveall",
				ex:    "wqa",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: "",
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{
			key:   "?",
			label: "space.commands",
			cmd:   "command_palette",
			when:  inFull | notSingle,
			run:   func(a *Core) []Effect { return a.Pal.Show(a.Root, ">") },
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: "",
		},
	}
}

// spaceGroupPending is the Pending of the group key of the first level of the
// Space tree ("space w"). Pending " " is the first level itself.
func spaceGroupPending(key string) string { return "space " + key }

// spaceLevel is the level of the Space tree the next key picks from, and the
// group it is in (nil on the first level).
func (a *Core) spaceLevel() ([]keyNode, *keyNode) {
	if a.Helix.Pending == " " {
		return spaceTree, nil
	}
	g := findKeyNode(spaceTree, strings.TrimPrefix(a.Helix.Pending, "space "))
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
	if w&textTab != 0 && (t == nil || t.Kind() != TabText) {
		return false
	}
	if w&inFull == 0 && t != nil && t.Kind() == TabText && a.FullPreview(t) {
		return false
	}
	if w&diffMode != 0 && !a.Gd.On {
		return false
	}
	if w&prShown != 0 && !a.Gd.PrShown() {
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
// clears Pending. What it runs acts on the file (Cur), also with the cursor on
// the left side of a diff, except that what edits at the cursor is refused there
// (editTab): a leaf runs, a group waits for the next key (Pending is the
// group's). A key that is not a usable row of the level does nothing.
func (a *Core) spaceKey(key string) []Effect {
	rows, group := a.spaceLevel()
	a.Helix.Pending = ""
	if group != nil && !a.usable(group) {
		return nil
	}
	n := findKeyNode(rows, key)
	if n == nil || !a.usable(n) {
		return nil
	}
	if n.rows != nil {
		a.Helix.Pending = spaceGroupPending(n.key)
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
	a.Helix.Pending = " "
	var out []Effect
	for _, k := range keys {
		out = append(out, a.spaceKey(k)...)
	}
	return out
}

// SpaceMenu is the guide of the level of the Space tree waiting for a key: its
// heading and the rows usable now. ok is false when no level is waiting.
func (a *Core) SpaceMenu() (title msg.Msg, items []KeyItem, ok bool) {
	if !a.Helix.InSpaceTree() || a.Pal.Open || a.Cmd.Open {
		return msg.Msg{Key: "", Args: nil}, nil, false
	}
	rows, group := a.spaceLevel()
	title = msg.S(" Space")
	if group != nil {
		title = msg.T(group.title)
	}
	for i := range rows {
		if a.usable(&rows[i]) {
			items = append(items, KeyItem{Key: rows[i].key, Label: rows[i].label, Group: rows[i].rows != nil})
		}
	}
	return title, items, true
}

// ---- leaves that are more than a call ----

// spaceTreeFocus is Space e: go to the file tree.
func (a *Core) spaceTreeFocus() []Effect {
	// The tree is the GUI's: ask it for the focus instead of moving to our own.
	if a.GUI.treeHidden && a.GUI.focusExplorer != nil && a.GUI.focusExplorer() == nil {
		return nil
	}
	a.SetSide(true)
	// The tree opens on the file being edited, also after its cursor went elsewhere.
	if t := a.Cur(); t != nil && t.Path() != "" {
		a.reveal(t.Path())
	}
	return a.SetFocus(FocusExplorer)
}

// copySystem is Space y: copy the selection (or the character under the
// cursor) to the system clipboard.
func (a *Core) copySystem() []Effect {
	if t := a.sideTab(); t != nil && t.Kind() == TabText {
		s, e := t.Buf.SelectionOrChar()
		a.CopyText(t.Buf.TextRange(s, e))
		a.Status.InfoText(msg.T("helix.copied"))
	}
	return nil
}

// pasteSystem is Space p / Space P: paste the system clipboard after or
// before the selection.
func (a *Core) pasteSystem(after bool) []Effect {
	t := a.editTab()
	if t == nil {
		return nil
	}
	if s, ok := clipboard.Read(); ok {
		return a.edited(t, helix.Put(t.Buf, s, after))
	}
	return nil
}

// MenuOverlay is a menu of key items titled title (the guide of the Space tree
// or the `?` list of a place), as a popup.Overlay. Each Item has the
// translated label in Label and the key, as KeyName shows it, in Detail. It has no
// place in a pane (the drawer puts it in a corner). It changes nothing.
// Drawing it as cells is drawMenu's work.
func MenuOverlay(title msg.Msg, items []KeyItem) popup.Overlay {
	var out []popup.Item
	for _, it := range items {
		out = append(out, popup.Item{
			Label:   msg.T(it.Label),
			Detail:  msg.S(KeyName(it.Key)),
			Group:   it.Group,
			Kind:    msg.Msg{Key: "", Args: nil},
			Matched: nil,
		})
	}
	return popup.Overlay{
		Kind:   popup.OverlayMenu,
		Title:  title,
		Pane:   "",
		At:     nil,
		Lines:  nil,
		Items:  out,
		Active: 0,
		Field:  nil,
		View:   nil,
		Hint:   msg.Msg{Key: "", Args: nil},
	}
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

// fillExRuns gives a leaf that has an ex and no run the run of its ":" command,
// so that the ":" command is written once.
func fillExRuns(rows []keyNode) {
	for i := range rows {
		n := &rows[i]
		if n.rows != nil {
			fillExRuns(n.rows)
		} else if n.run == nil && n.ex != "" {
			ex := n.ex
			n.run = func(a *Core) []Effect { return a.ExecCommand(ex) }
		}
	}
}
