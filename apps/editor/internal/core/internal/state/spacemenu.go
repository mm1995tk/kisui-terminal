package state

import (
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/clipboard"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/review"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// KeyItem is one row of a list of keys (the guide of the Space tree, the `?`
// list of a place, the foot of the search window): the key and the key of its
// translated label. Group is set on a group of the Space tree: its key waits
// for another key instead of running something, and the guide shows it apart
// from the leaves, as the leader guide of kisui-terminal does.
type KeyItem struct {
	Key   string
	Label dict.Sentence
	Group bool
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
	inField                    // also in a field of another App
)

// keyNode is one row of a table of keys: the Space tree, or the table of a
// place (areaTables). A leaf has run, which its key runs; a group (only in
// the Space tree) has rows, the next level, and title, the heading of that
// level's guide. The guide and the keys accepted both come from the table, so
// a row added to it is shown and works, and a key that is not in it does
// nothing there.
type keyNode struct {
	key   string
	label dict.Sentence // the label in the guide
	also  []string      // other keys that run the same leaf (not shown in the guide)
	when  when          // a row in a group also needs the group to be usable
	// ok, when set, is one more condition for the row to be usable: shown in
	// the guide and run by its key. Rows of a place may share a key when their
	// ok never hold at once (a key that means one thing or another by state).
	ok  func(a *State) bool
	run func(a *State) []Effect
	// cmd is the name of a leaf of the Space tree as a command that [keys.*]
	// of config.toml can bind (Helix's name when Helix has the operation). ex
	// is the ":" command that does the same, without the colon: an operation
	// that has one needs no name of its own, because ":" commands can be
	// bound already. Every leaf of the Space tree has a cmd or an ex.
	cmd   string
	ex    string
	rows  []keyNode
	title dict.Sentence // a group's heading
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
var spaceCommands = map[string]func(a *State) []Effect{}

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
		if editkeys.IsCommand(n.cmd) || isSpaceCommand(n.cmd) {
			panic("duplicate command name " + n.cmd)
		}
		chain := slices.Clone(groups)
		spaceCommands[n.cmd] = func(a *State) []Effect {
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
			label: dict.Dict.SpaceOpenFile,
			cmd:   "file_picker",
			when:  inFull | notSingle,
			run:   func(a *State) []Effect { return a.pal.Show(a.root, "") },
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{key: "b", label: dict.Dict.SpaceFiles, title: dict.Dict.SpaceFilesTitle, when: inFull, rows: []keyNode{
			{
				key:   "b",
				label: dict.Dict.SpaceBuffers,
				cmd:   "buffer_picker",
				when:  inFull | notSingle,
				run:   (*State).BufferPicker,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "s",
				label: dict.Dict.SpaceSave,
				ex:    "w",
				when:  inFull,
				run:   func(a *State) []Effect { return shown(a.save()) },
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "S",
				label: dict.Dict.SpaceSaveAll,
				ex:    "wa",
				when:  inFull,
				run:   func(a *State) []Effect { return shown(a.saveAll()) },
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "a",
				label: dict.Dict.SpaceSaveAs,
				cmd:   "save_as",
				when:  inFull,
				run:   (*State).saveAs,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "n",
				label: dict.Dict.SpaceNewFile,
				cmd:   "new_file",
				when:  inFull | notSingle,
				run:   (*State).newFile,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "d",
				label: dict.Dict.SpaceClose,
				ex:    "bc",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "o",
				label: dict.Dict.SpaceCloseOthers,
				ex:    "bco",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "D",
				label: dict.Dict.SpaceCloseAll,
				ex:    "bca",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "r",
				label: dict.Dict.SpaceReload,
				ex:    "reload",
				when:  inFull | textTab,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "y",
				label: dict.Dict.SpaceCopyRel,
				ex:    "copy-rel",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "Y",
				label: dict.Dict.SpaceCopyAbs,
				ex:    "copy-abs",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: nil,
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
			label: dict.Dict.SpaceGrep,
			cmd:   "global_search",
			when:  inFull | notSingle,
			run:   func(a *State) []Effect { return a.OpenSearch(search.FQuery) },
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "e",
			label: dict.Dict.PaneTree,
			cmd:   "focus_file_tree",
			when:  inFull | notSingle,
			run:   (*State).spaceTreeFocus,
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "t",
			label: dict.Dict.PaneTerminal,
			ex:    "sh",
			when:  inFull | notSingle,
			run:   (*State).ToggleTerm,
			also:  nil,
			ok:    nil,
			cmd:   "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "m",
			label: dict.Dict.SpacePreview,
			ex:    "preview",
			when:  inFull,
			run:   (*State).TogglePreview,
			also:  nil,
			ok:    nil,
			cmd:   "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "a",
			label: dict.Dict.SpaceSendToAgent,
			cmd:   "send_to_agent",
			when:  inFull | notSingle,
			run:   (*State).SendContext,
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "y",
			label: dict.Dict.SpaceCopy,
			cmd:   "yank_to_clipboard",
			when:  inFull | textTab | inField,
			run:   (*State).copySystem,
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "p",
			label: dict.Dict.SpacePasteAfter,
			cmd:   "paste_clipboard_after",
			when:  textTab | inField,
			run:   func(a *State) []Effect { return a.pasteSystem(true) },
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "P",
			label: dict.Dict.SpacePasteBefore,
			cmd:   "paste_clipboard_before",
			when:  textTab | inField,
			run:   func(a *State) []Effect { return a.pasteSystem(false) },
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{
			key:   "r",
			label: dict.Dict.SpaceYanks,
			cmd:   "yank_picker",
			when:  textTab | inField,
			run:   (*State).yankPicker,
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: nil,
		},
		{key: "l", label: dict.Dict.SpaceLSP, title: dict.Dict.SpaceLSPTitle, when: inFull, rows: []keyNode{
			{
				key:   "r",
				label: dict.Dict.SpaceRename,
				cmd:   "rename_symbol",
				when:  textTab,
				run:   func(a *State) []Effect { return a.rename(a.editTab()) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   ".",
				label: dict.Dict.LSPCodeActions,
				cmd:   "code_action",
				when:  textTab,
				run:   (*State).codeAction,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "s",
				label: dict.Dict.SpaceSymbols,
				cmd:   "symbol_picker",
				when:  textTab | notSingle,
				run:   (*State).documentSymbols,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "S",
				label: dict.Dict.SpaceWorkspaceSymbols,
				cmd:   "workspace_symbol_picker",
				when:  textTab,
				run:   (*State).workspaceSymbols,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "d",
				label: dict.Dict.SpaceDiagnostics,
				cmd:   "diagnostics_picker",
				when:  inFull | notSingle,
				run:   (*State).diagnosticPicker,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "f",
				label: dict.Dict.SpaceFormat,
				ex:    "fmt",
				when:  textTab,
				run:   func(a *State) []Effect { return a.formatNow() },
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "p",
				label: dict.Dict.SpaceSignature,
				ex:    "signature",
				when:  textTab,
				run:   func(a *State) []Effect { return a.signatureHelp(a.CurText(), true) },
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "R",
				label: dict.Dict.SpaceLSPRestart,
				ex:    "lsp-restart",
				when:  inFull | notSingle,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{key: "k", label: dict.Dict.SpaceMarks, title: dict.Dict.SpaceMarksTitle, when: notSingle, rows: []keyNode{
			{
				key:   "n",
				label: dict.Dict.SpaceMarksNext,
				cmd:   "goto_next_mark",
				when:  notSingle,
				run:   func(a *State) []Effect { return a.gotoMark(a.CurText(), 1) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "p",
				label: dict.Dict.SpaceMarksPrev,
				cmd:   "goto_prev_mark",
				when:  notSingle,
				run:   func(a *State) []Effect { return a.gotoMark(a.CurText(), -1) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "d",
				label: dict.Dict.SpaceMarksDone,
				cmd:   "remove_mark",
				when:  textTab,
				run:   (*State).removeMarkAtCursor,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "D",
				label: dict.Dict.SpaceMarksClearFile,
				cmd:   "remove_file_marks",
				when:  textTab,
				run:   (*State).removeFileMarks,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "l",
				label: dict.Dict.SpaceMarksList,
				cmd:   "mark_picker",
				when:  notSingle,
				run:   (*State).markPicker,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{key: "g", label: dict.Dict.SpaceDiff, title: dict.Dict.SpaceDiffTitle, when: inFull | notSingle, rows: []keyNode{
			{
				key:   "q",
				label: dict.Dict.SpaceDiffClose,
				ex:    "gd off",
				when:  inFull | diffMode,
				run:   (*State).closeDiff,
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "p",
				label: dict.Dict.SpaceDiffPR,
				cmd:   "toggle_diff_pr",
				when:  inFull,
				run:   func(a *State) []Effect { return a.OpenDiff(gitdiff.BasePR) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "h",
				label: dict.Dict.SpaceDiffHead,
				ex:    "gd",
				when:  inFull,
				run:   func(a *State) []Effect { return a.OpenDiff(gitdiff.BaseHead) },
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "x",
				label: dict.Dict.SpaceDiffCycle,
				ex:    "gd cycle",
				when:  inFull | diffMode,
				run:   (*State).CycleSides,
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "c",
				label: dict.Dict.PaneChanges,
				cmd:   "focus_changes",
				when:  inFull | diffMode,
				run:   (*State).focusChangesList,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{key: "v", label: dict.Dict.SpaceReview, title: dict.Dict.ReviewHint, when: inFull | prShown | notSingle, rows: []keyNode{
			{
				key:   "c",
				label: dict.Dict.ReviewItemComment,
				cmd:   "review_comment",
				when:  inFull,
				run:   (*State).commentLines,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "C",
				label: dict.Dict.ReviewItemFileComment,
				cmd:   "review_file_comment",
				when:  inFull,
				run:   (*State).commentFile,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "t",
				label: dict.Dict.ReviewItemThread,
				cmd:   "review_thread",
				when:  inFull,
				run:   (*State).openThread,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "v",
				label: dict.Dict.ReviewItemViewed,
				cmd:   "review_toggle_viewed",
				when:  inFull,
				run:   (*State).toggleViewed,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "A",
				label: dict.Dict.ReviewItemApprove,
				cmd:   "review_approve",
				when:  inFull,
				run:   func(a *State) []Effect { return a.startSubmit(review.Approve) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "R",
				label: dict.Dict.ReviewItemRequest,
				cmd:   "review_request_changes",
				when:  inFull,
				run:   func(a *State) []Effect { return a.startSubmit(review.RequestChanges) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "S",
				label: dict.Dict.ReviewItemCommentOnly,
				cmd:   "review_comment_only",
				when:  inFull,
				run:   func(a *State) []Effect { return a.startSubmit(review.CommentOnly) },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "y",
				label: dict.Dict.ReviewItemCopyURL,
				cmd:   "copy_pr_url",
				when:  inFull,
				run:   (*State).copyPRURL,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "o",
				label: dict.Dict.ReviewItemOpenURL,
				cmd:   "open_pr_url",
				when:  inFull,
				run:   (*State).openPRURL,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{key: "w", label: dict.Dict.SpaceWindow, title: dict.Dict.WindowHint, when: inFull | notSingle, rows: []keyNode{
			{
				key:   "v",
				label: dict.Dict.WindowItemSplit,
				ex:    "vsplit",
				also:  []string{"s"},
				when:  inFull,
				run:   (*State).SplitOpen,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "h",
				label: dict.Dict.WindowItemLeft,
				cmd:   "jump_view_left",
				also:  []string{"left"},
				when:  inFull,
				run:   func(a *State) []Effect { return a.FocusPane(0) },
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "l",
				label: dict.Dict.WindowItemRight,
				cmd:   "jump_view_right",
				also:  []string{"right"},
				when:  inFull,
				run:   func(a *State) []Effect { return a.FocusPane(1) },
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "w",
				label: dict.Dict.WindowItemOther,
				cmd:   "rotate_view",
				when:  inFull,
				run:   (*State).focusOtherPane,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "q",
				label: dict.Dict.WindowItemClose,
				cmd:   "wclose",
				when:  inFull,
				run:   func(a *State) []Effect { a.closeSplit(false); return nil },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "o",
				label: dict.Dict.WindowItemOnly,
				ex:    "only",
				when:  inFull,
				run:   func(a *State) []Effect { a.closeSplit(true); return nil },
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "r",
				label: dict.Dict.WindowItemResize,
				cmd:   "resize_window",
				when:  inFull,
				run:   (*State).StartResize,
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "b",
				label: dict.Dict.WindowItemSidebar,
				cmd:   "toggle_sidebar",
				when:  inFull,
				run:   func(a *State) []Effect { a.ToggleSide(); return nil },
				also:  nil,
				ok:    nil,
				ex:    "",
				rows:  nil,
				title: nil,
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{key: "o", label: dict.Dict.SpaceSettings, title: dict.Dict.SpaceSettingsTitle, when: inFull, rows: []keyNode{
			{
				key:   "t",
				label: dict.Dict.SpaceTheme,
				ex:    "theme",
				when:  inFull,
				run:   (*State).themePicker,
				also:  nil,
				ok:    nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "r",
				label: dict.Dict.SpaceConfigReload,
				ex:    "config-reload",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "f",
				label: dict.Dict.SpaceTrust,
				ex:    "trust",
				when:  inFull | notSingle,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
		},
			also: nil,
			ok:   nil,
			run:  nil,
			cmd:  "",
			ex:   "",
		},
		{key: "q", label: dict.Dict.SpaceQuit, title: dict.Dict.SpaceQuitTitle, when: inFull, rows: []keyNode{
			{
				key:   "q",
				label: dict.Dict.SpaceQuitQuit,
				ex:    "q",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "Q",
				label: dict.Dict.SpaceQuitForce,
				ex:    "q!",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "w",
				label: dict.Dict.SpaceQuitSaveAll,
				ex:    "wqa",
				when:  inFull,
				also:  nil,
				ok:    nil,
				run:   nil,
				cmd:   "",
				rows:  nil,
				title: nil,
			},
			{
				key:   "r",
				label: dict.Dict.SpaceQuitRestart,
				cmd:   "restart_editor",
				when:  inFull,
				run:   (*State).Restart,
				ok:    func(a *State) bool { return a.restarts },
				also:  nil,
				ex:    "",
				rows:  nil,
				title: nil,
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
			label: dict.Dict.SpaceCommands,
			cmd:   "command_palette",
			when:  inFull | notSingle,
			run:   func(a *State) []Effect { return a.pal.Show(a.root, ">") },
			also:  nil,
			ok:    nil,
			ex:    "",
			rows:  nil,
			title: nil,
		},
	}
}

// spaceGroupPending is the Pending of the group key of the first level of the
// Space tree ("space w"). Pending " " is the first level itself.
func spaceGroupPending(key string) string { return "space " + key }

// spaceLevel is the level of the Space tree the next key picks from, and the
// group it is in (nil on the first level).
func (a *State) spaceLevel() ([]keyNode, *keyNode) {
	if a.editKeys.Pending == " " {
		return spaceTree, nil
	}
	g := findKeyNode(spaceTree, strings.TrimPrefix(a.editKeys.Pending, "space "))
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
func (a *State) usable(n *keyNode) bool {
	w := n.when
	if a.single && w&notSingle != 0 || a.embedded != nil && w&inField == 0 {
		return false
	}
	t := a.Cur()
	if w&textTab != 0 && (t == nil || t.Kind() != TabText) {
		return false
	}
	if w&inFull == 0 && t != nil && t.Kind() == TabText && a.FullPreview(t) {
		return false
	}
	if w&diffMode != 0 && !a.gd.On {
		return false
	}
	if w&prShown != 0 && !a.gd.PrShown() {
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
func (a *State) spaceKey(key string) []Effect {
	rows, group := a.spaceLevel()
	a.editKeys.Pending = ""
	if group != nil && !a.usable(group) {
		return nil
	}
	n := findKeyNode(rows, key)
	if n == nil || !a.usable(n) {
		return nil
	}
	if n.rows != nil {
		a.editKeys.Pending = spaceGroupPending(n.key)
		return nil
	}
	return n.run(a)
}

// spaceKeyAllowed reports whether key may be pressed over the full-width
// Markdown preview while the Space tree waits for it.
func (a *State) spaceKeyAllowed(key string) bool {
	if key == "esc" {
		return true
	}
	rows, _ := a.spaceLevel()
	n := findKeyNode(rows, key)
	return n != nil && a.usable(n)
}

// SpaceMode runs Space and then keys, as if they were pressed one after
// another: SpaceMode("g", "p") is Space g p.
func (a *State) SpaceMode(keys ...string) []Effect {
	a.editKeys.Pending = " "
	var out []Effect
	for _, k := range keys {
		out = append(out, a.spaceKey(k)...)
	}
	return out
}

// SpaceMenu is the guide of the level of the Space tree waiting for a key: its
// heading and the rows usable now. ok is false when no level is waiting.
func (a *State) SpaceMenu() (title msg.Msg, items []KeyItem, ok bool) {
	if !a.editKeys.InSpaceTree() || a.pal.Open || a.cmd.Open {
		return msg.S(""), nil, false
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
func (a *State) spaceTreeFocus() []Effect {
	a.SetSide(true)
	// The tree opens on the file being edited, also after its cursor went elsewhere.
	if t := a.Cur(); t != nil && t.Path() != "" {
		a.reveal(t.Path())
	}
	return a.SetFocus(FocusExplorer)
}

// copySystem is Space y: copy the selection (or the character under the
// cursor) to the system clipboard.
func (a *State) copySystem() []Effect {
	if t := a.sideTab(); t != nil && t.Kind() == TabText {
		s, e := t.Buf.SelectionOrChar()
		text := t.Buf.TextRange(s, e)
		a.keepYank(t, text, s)
		a.copyOnly(text)
		a.status.Info(msg.T(dict.Dict.EditingCopied))
	}
	return nil
}

// pasteSystem is Space p / Space P: paste the system clipboard after or
// before the selection.
func (a *State) pasteSystem(after bool) []Effect {
	t := a.editTab()
	if t == nil {
		return nil
	}
	if s, ok := clipboard.Read(); ok {
		return a.edited(t, editkeys.Put(t.Buf, s, after))
	}
	return nil
}

// KeyTableLabels is every label and heading in the Space tree and the tables of
// the places, for a test of them.
func KeyTableLabels() []dict.Sentence {
	var out []dict.Sentence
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
		if t := areaTables[ar]; t.title != nil {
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
			n.run = func(a *State) []Effect { return a.ExecCommand(ex) }
		}
	}
}
