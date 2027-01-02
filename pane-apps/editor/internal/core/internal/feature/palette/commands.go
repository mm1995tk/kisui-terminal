package palette

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Command is a command as ">" lists it. Cmd is the name of what it does, or Ex in its place
// the ":" command that does it, without the colon.
type Command struct {
	Name, Key msg.Msg
	Cmd, Ex   string
}

// Commands is the commands that ">" lists. What each does is the editor's to know.
func Commands() []Command {
	return []Command{
		{Name: msg.T(dict.Dict.CommandSave), Key: msg.S("Ctrl+S / Space b s"), Cmd: "", Ex: "w"},
		{Name: msg.T(dict.Dict.CommandSaveAs), Key: msg.S(""), Cmd: "save_as", Ex: ""},
		{Name: msg.T(dict.Dict.CommandSaveAll), Key: msg.S("Space b S"), Cmd: "", Ex: "wa"},
		{Name: msg.T(dict.Dict.CommandNewFile), Key: msg.S("Space b n"), Cmd: "new_file", Ex: ""},
		{Name: msg.T(dict.Dict.CommandOpenFile), Key: msg.S("Space f"), Cmd: "file_picker", Ex: ""},
		{Name: msg.T(dict.Dict.CommandCopyRel), Key: msg.T(dict.Dict.CommandCopyRelKey), Cmd: "", Ex: "copy-rel"},
		{Name: msg.T(dict.Dict.CommandCopyAbs), Key: msg.T(dict.Dict.CommandCopyAbsKey), Cmd: "", Ex: "copy-abs"},
		{Name: msg.T(dict.Dict.CommandReload), Key: msg.S("Space b r"), Cmd: "", Ex: "reload"},
		{Name: msg.T(dict.Dict.CommandCloseTab), Key: msg.S("Space b d"), Cmd: "", Ex: "bc"},
		{Name: msg.T(dict.Dict.CommandCloseAll), Key: msg.S("Space b D"), Cmd: "", Ex: "bca"},
		{Name: msg.T(dict.Dict.CommandCloseOthers), Key: msg.S("Space b o"), Cmd: "", Ex: "bco"},
		{Name: msg.T(dict.Dict.CommandBuffers), Key: msg.S("Space b b"), Cmd: "buffer_picker", Ex: ""},
		{Name: msg.T(dict.Dict.CommandSidebar), Key: msg.S("Space w b"), Cmd: "toggle_sidebar", Ex: ""},
		{Name: msg.T(dict.Dict.CommandFocusTree), Key: msg.S("Space e"), Cmd: "", Ex: "tree"},
		{Name: msg.T(dict.Dict.CommandPreview), Key: msg.S("Space m"), Cmd: "", Ex: "preview"},
		{Name: msg.T(dict.Dict.CommandTerminal), Key: msg.S("Ctrl+`"), Cmd: "", Ex: "sh"},
		{Name: msg.T(dict.Dict.CommandResize), Key: msg.S("Space w r"), Cmd: "resize_window", Ex: ""},
		{Name: msg.T(dict.Dict.CommandResetSizes), Key: msg.T(dict.Dict.CommandResetSizesKey), Cmd: "reset_sizes", Ex: ""},
		{Name: msg.T(dict.Dict.CommandLastFile), Key: msg.S("ga"), Cmd: "goto_last_accessed_file", Ex: ""},
		{Name: msg.T(dict.Dict.CommandSplit), Key: msg.S("Space w v"), Cmd: "", Ex: "vsplit"},
		{Name: msg.T(dict.Dict.CommandSplitFocus), Key: msg.S("Space w h l w"), Cmd: "rotate_view", Ex: ""},
		{Name: msg.T(dict.Dict.CommandSplitClose), Key: msg.S("Space w q o"), Cmd: "", Ex: "only"},
		{Name: msg.T(dict.Dict.CommandFind), Key: msg.S("Ctrl+F / /"), Cmd: "search", Ex: ""},
		{Name: msg.T(dict.Dict.CommandGoTo), Key: msg.T(dict.Dict.CommandGoToKey), Cmd: "goto_line_prompt", Ex: ""},
		{Name: msg.T(dict.Dict.CommandBack), Key: msg.S("Ctrl+O / Alt+←"), Cmd: "jump_backward", Ex: ""},
		{Name: msg.T(dict.Dict.CommandForward), Key: msg.S("Ctrl+I / Alt+→"), Cmd: "jump_forward", Ex: ""},
		{Name: msg.T(dict.Dict.CommandUndo), Key: msg.S("u / Ctrl+Z"), Cmd: "undo", Ex: ""},
		{Name: msg.T(dict.Dict.CommandRedo), Key: msg.S("U / Ctrl+Y"), Cmd: "redo", Ex: ""},
		{Name: msg.T(dict.Dict.CommandToggleComment), Key: msg.S("Ctrl+C / Ctrl+/"), Cmd: "toggle_comments", Ex: ""},
		{Name: msg.T(dict.Dict.CommandGrep), Key: msg.S("Space /"), Cmd: "global_search", Ex: ""},
		{Name: msg.T(dict.Dict.CommandSendContext), Key: msg.S("Space a"), Cmd: "send_to_agent", Ex: ""},
		{Name: msg.T(dict.Dict.CommandSignature), Key: msg.S("Space l p"), Cmd: "", Ex: "signature"},
		{Name: msg.T(dict.Dict.CommandHover), Key: msg.S("K"), Cmd: "hover", Ex: ""},
		{Name: msg.T(dict.Dict.CommandDefinition), Key: msg.S("gd / F12"), Cmd: "goto_definition", Ex: ""},
		{Name: msg.T(dict.Dict.CommandReferences), Key: msg.S("gr / Shift+F12"), Cmd: "goto_reference", Ex: ""},
		{Name: msg.T(dict.Dict.CommandRename), Key: msg.S("Space l r / F2"), Cmd: "rename_symbol", Ex: ""},
		{Name: msg.T(dict.Dict.CommandCodeAction), Key: msg.S("Space l ."), Cmd: "code_action", Ex: ""},
		{Name: msg.T(dict.Dict.CommandSymbols), Key: msg.S("Space l s"), Cmd: "symbol_picker", Ex: ""},
		{Name: msg.T(dict.Dict.CommandWorkspaceSymbols), Key: msg.S("Space l S"), Cmd: "workspace_symbol_picker", Ex: ""},
		{Name: msg.T(dict.Dict.CommandFormat), Key: msg.S("Space l f"), Cmd: "", Ex: "fmt"},
		{Name: msg.T(dict.Dict.CommandDiagnostics), Key: msg.S("Space l d"), Cmd: "diagnostics_picker", Ex: ""},
		{Name: msg.T(dict.Dict.CommandLSPRestart), Key: msg.S("Space l R"), Cmd: "", Ex: "lsp-restart"},
		{Name: msg.T(dict.Dict.CommandDiffHead), Key: msg.S("Space g h"), Cmd: "", Ex: "gd"},
		{Name: msg.T(dict.Dict.CommandDiffPR), Key: msg.S("Space g p"), Cmd: "toggle_diff_pr", Ex: ""},
		{Name: msg.T(dict.Dict.CommandDiffClose), Key: msg.S("Space g q"), Cmd: "", Ex: "gd off"},
		{Name: msg.T(dict.Dict.CommandDiffPRPick), Key: msg.S(""), Cmd: "", Ex: "pr"},
		{Name: msg.T(dict.Dict.CommandDiffCycle), Key: msg.S("Space g x"), Cmd: "", Ex: "gd cycle"},
		{Name: msg.T(dict.Dict.CommandDiffPRHead), Key: msg.S(""), Cmd: "", Ex: "gd pr-head"},
		{Name: msg.T(dict.Dict.CommandDiffSplit), Key: msg.S(""), Cmd: "toggle_diff_split", Ex: ""},
		{Name: msg.T(dict.Dict.CommandDiffChanges), Key: msg.S("Space g c"), Cmd: "focus_changes", Ex: ""},
		{Name: msg.T(dict.Dict.CommandReviewComment), Key: msg.S("Space v c"), Cmd: "review_comment", Ex: ""},
		{Name: msg.T(dict.Dict.CommandReviewFileComment), Key: msg.S("Space v C"), Cmd: "review_file_comment", Ex: ""},
		{Name: msg.T(dict.Dict.CommandReviewThread), Key: msg.S("Space v t"), Cmd: "review_thread", Ex: ""},
		{Name: msg.T(dict.Dict.CommandReviewViewed), Key: msg.S("Space v v"), Cmd: "review_toggle_viewed", Ex: ""},
		{Name: msg.T(dict.Dict.CommandReviewApprove), Key: msg.S("Space v A"), Cmd: "review_approve", Ex: ""},
		{Name: msg.T(dict.Dict.CommandReviewRequest), Key: msg.S("Space v R"), Cmd: "review_request_changes", Ex: ""},
		{Name: msg.T(dict.Dict.CommandReviewCommentOnly), Key: msg.S("Space v S"), Cmd: "review_comment_only", Ex: ""},
		{Name: msg.T(dict.Dict.CommandReviewCopyURL), Key: msg.S("Space v y"), Cmd: "copy_pr_url", Ex: ""},
		{Name: msg.T(dict.Dict.CommandReviewOpenURL), Key: msg.S("Space v o"), Cmd: "open_pr_url", Ex: ""},
		{Name: msg.T(dict.Dict.CommandTreeRefresh), Key: msg.S("R"), Cmd: "tree_refresh", Ex: ""},
		{Name: msg.T(dict.Dict.CommandTreeNewFile), Key: msg.S("a"), Cmd: "tree_new_file", Ex: ""},
		{Name: msg.T(dict.Dict.CommandTreeNewFolder), Key: msg.S("A"), Cmd: "tree_new_folder", Ex: ""},
		{Name: msg.T(dict.Dict.CommandTreeRename), Key: msg.S("r"), Cmd: "tree_rename", Ex: ""},
		{Name: msg.T(dict.Dict.CommandTreeDelete), Key: msg.S("d"), Cmd: "tree_delete", Ex: ""},
		{Name: msg.T(dict.Dict.CommandTheme), Key: msg.T(dict.Dict.CommandThemeKey), Cmd: "", Ex: "theme"},
		{Name: msg.T(dict.Dict.CommandReloadConfig), Key: msg.S("Space o r"), Cmd: "", Ex: "config-reload"},
		{Name: msg.T(dict.Dict.CommandQuit), Key: msg.S("Ctrl+Q / Space q q"), Cmd: "quit_editor", Ex: ""},
	}
}
