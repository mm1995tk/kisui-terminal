package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Command is an entry of the command palette: its name, its key and what it
// does.
type Command struct {
	Name msg.Msg
	Key  msg.Msg
	run  func(a *State) []Effect
}

func defaultCommands() []Command {
	return []Command{
		{Name: msg.T(dict.Dict.CommandSave), Key: msg.S("Ctrl+S / Space b s"), run: func(a *State) []Effect { return shown(a.save()) }},
		{Name: msg.T(dict.Dict.CommandSaveAs), Key: msg.S(""), run: func(a *State) []Effect { return a.saveAs() }},
		{Name: msg.T(dict.Dict.CommandSaveAll), Key: msg.S("Space b S"), run: func(a *State) []Effect { a.saveAll(); return nil }},
		{Name: msg.T(dict.Dict.CommandNewFile), Key: msg.S("Space b n"), run: func(a *State) []Effect { return a.newFile() }},
		{Name: msg.T(dict.Dict.CommandOpenFile), Key: msg.S("Space f"), run: func(a *State) []Effect { return a.pal.Show(a.root, "") }},
		{Name: msg.T(dict.Dict.CommandCopyRel), Key: msg.T(dict.Dict.CommandCopyRelKey), run: func(a *State) []Effect { return a.CopyActivePath() }},
		{Name: msg.T(dict.Dict.CommandCopyAbs), Key: msg.T(dict.Dict.CommandCopyAbsKey), run: func(a *State) []Effect { a.copyPath(a.activePath(), true); return nil }},
		{Name: msg.T(dict.Dict.CommandReload), Key: msg.S("Space b r"), run: func(a *State) []Effect { a.reloadFile(); return nil }},
		{Name: msg.T(dict.Dict.CommandCloseTab), Key: msg.S("Space b d"), run: func(a *State) []Effect { return a.CloseTab(false) }},
		{Name: msg.T(dict.Dict.CommandCloseAll), Key: msg.S("Space b D"), run: func(a *State) []Effect { return a.CloseTabs(nil, false) }},
		{Name: msg.T(dict.Dict.CommandCloseOthers), Key: msg.S("Space b o"), run: func(a *State) []Effect {
			if a.desk.CurTab() == nil {
				return nil
			}
			return a.CloseTabs(a.desk.CurTab(), false)
		}},
		{Name: msg.T(dict.Dict.CommandBuffers), Key: msg.S("Space b b"), run: func(a *State) []Effect { return a.BufferPicker() }},
		{Name: msg.T(dict.Dict.CommandSidebar), Key: msg.S("Space w b"), run: func(a *State) []Effect { a.ToggleSide(); return nil }},
		{Name: msg.T(dict.Dict.CommandFocusTree), Key: msg.S("Space e"), run: func(a *State) []Effect { a.SetSide(true); return a.SetFocus(regions.FocusExplorer) }},
		{Name: msg.T(dict.Dict.CommandPreview), Key: msg.S("Space m"), run: func(a *State) []Effect { return a.TogglePreview() }},
		{Name: msg.T(dict.Dict.CommandTerminal), Key: msg.S("Ctrl+`"), run: func(a *State) []Effect { return a.ToggleTerm() }},
		{Name: msg.T(dict.Dict.CommandResize), Key: msg.S("Space w r"), run: func(a *State) []Effect { return a.StartResize() }},
		{Name: msg.T(dict.Dict.CommandResetSizes), Key: msg.T(dict.Dict.CommandResetSizesKey), run: func(a *State) []Effect { a.ResetPanes(); return nil }},
		{Name: msg.T(dict.Dict.CommandLastFile), Key: msg.S("ga"), run: func(a *State) []Effect { a.deskDid(a.desk.ShowLast(a.desk.Cur())); return nil }},
		{Name: msg.T(dict.Dict.CommandSplit), Key: msg.S("Space w v"), run: func(a *State) []Effect { return a.SplitOpen() }},
		{Name: msg.T(dict.Dict.CommandSplitFocus), Key: msg.S("Space w h l w"), run: func(a *State) []Effect { return a.focusOtherPane() }},
		{Name: msg.T(dict.Dict.CommandSplitClose), Key: msg.S("Space w q o"), run: func(a *State) []Effect { a.deskDid(a.desk.Unsplit(true)); return nil }},
		{Name: msg.T(dict.Dict.CommandFind), Key: msg.S("Ctrl+F / /"), run: func(a *State) []Effect {
			return a.OpenFind(a.desk.Side(), false)
		}},
		{Name: msg.T(dict.Dict.CommandGoTo), Key: msg.T(dict.Dict.CommandGoToKey), run: func(a *State) []Effect { a.cmd.Open(cmdline.GoTo, ""); return nil }},
		{Name: msg.T(dict.Dict.CommandBack), Key: msg.S("Ctrl+O / Alt+←"), run: func(a *State) []Effect { return a.jump(a.desk.Cur(), -1) }},
		{Name: msg.T(dict.Dict.CommandForward), Key: msg.S("Ctrl+I / Alt+→"), run: func(a *State) []Effect { return a.jump(a.desk.Cur(), 1) }},
		{Name: msg.T(dict.Dict.CommandUndo), Key: msg.S("u / Ctrl+Z"), run: func(a *State) []Effect { a.editBuf(func(b *buffer.Buffer) { b.Undo() }); return nil }},
		{Name: msg.T(dict.Dict.CommandRedo), Key: msg.S("U / Ctrl+Y"), run: func(a *State) []Effect { a.editBuf(func(b *buffer.Buffer) { b.Redo() }); return nil }},
		{Name: msg.T(dict.Dict.CommandToggleComment), Key: msg.S("Ctrl+C / Ctrl+/"), run: func(a *State) []Effect { a.toggleComment(a.desk.Editable()); return nil }},
		{Name: msg.T(dict.Dict.CommandGrep), Key: msg.S("Space /"), run: func(a *State) []Effect { return a.OpenSearch(search.FQuery) }},
		{Name: msg.T(dict.Dict.CommandSendContext), Key: msg.S("Space a"), run: func(a *State) []Effect { return a.SendContext() }},
		{Name: msg.T(dict.Dict.CommandSignature), Key: msg.S("Space l p"), run: func(a *State) []Effect { return a.langDid(a.lang.Signature(&a.desk, a.desk.CurText())) }},
		{Name: msg.T(dict.Dict.CommandHover), Key: msg.S("K"), run: func(a *State) []Effect { return a.langDid(a.lang.Hover(&a.desk, a.desk.Cur())) }},
		{Name: msg.T(dict.Dict.CommandDefinition), Key: msg.S("gd / F12"), run: func(a *State) []Effect { return a.langDid(a.lang.Definition(&a.desk, a.desk.Cur())) }},
		{Name: msg.T(dict.Dict.CommandReferences), Key: msg.S("gr / Shift+F12"), run: func(a *State) []Effect { return a.langDid(a.lang.References(&a.desk, a.desk.Cur())) }},
		{Name: msg.T(dict.Dict.CommandRename), Key: msg.S("Space l r / F2"), run: func(a *State) []Effect { return a.rename(a.desk.Editable()) }},
		{Name: msg.T(dict.Dict.CommandCodeAction), Key: msg.S("Space l ."), run: func(a *State) []Effect { return a.codeAction() }},
		{Name: msg.T(dict.Dict.CommandSymbols), Key: msg.S("Space l s"), run: func(a *State) []Effect { return a.langDid(a.lang.DocumentSymbols(&a.desk, a.desk.Cur())) }},
		{Name: msg.T(dict.Dict.CommandWorkspaceSymbols), Key: msg.S("Space l S"), run: func(a *State) []Effect { return a.workspaceSymbols() }},
		{Name: msg.T(dict.Dict.CommandFormat), Key: msg.S("Space l f"), run: func(a *State) []Effect { return a.formatNow() }},
		{Name: msg.T(dict.Dict.CommandDiagnostics), Key: msg.S("Space l d"), run: func(a *State) []Effect { return a.langDid(a.lang.ListDiagnostics()) }},
		{Name: msg.T(dict.Dict.CommandLSPRestart), Key: msg.S("Space l R"), run: func(a *State) []Effect { return a.ExecCommand("lsp-restart") }},
		{Name: msg.T(dict.Dict.CommandDiffHead), Key: msg.S("Space g h"), run: func(a *State) []Effect { return a.OpenDiff(gitdiff.BaseHead) }},
		{Name: msg.T(dict.Dict.CommandDiffPR), Key: msg.S("Space g p"), run: func(a *State) []Effect { return a.OpenDiff(gitdiff.BasePR) }},
		{Name: msg.T(dict.Dict.CommandDiffClose), Key: msg.S("Space g q"), run: func(a *State) []Effect { return a.diffDid(a.desk.Diff().Command("off")) }},
		{Name: msg.T(dict.Dict.CommandDiffPRPick), Key: msg.S(""), run: func(a *State) []Effect { return a.prPicker() }},
		{Name: msg.T(dict.Dict.CommandDiffCycle), Key: msg.S("Space g x"), run: func(a *State) []Effect { return a.CycleSides() }},
		{Name: msg.T(dict.Dict.CommandDiffPRHead), Key: msg.S(""), run: func(a *State) []Effect { return a.diffDid(a.desk.Diff().Command("pr-head")) }},
		{Name: msg.T(dict.Dict.CommandDiffSplit), Key: msg.S(""), run: func(a *State) []Effect { a.toggleSplit(); return nil }},
		{Name: msg.T(dict.Dict.CommandDiffChanges), Key: msg.S("Space g c"), run: func(a *State) []Effect { return a.focusChangesList() }},
		{Name: msg.T(dict.Dict.CommandReviewComment), Key: msg.S("Space v c"), run: func(a *State) []Effect { return a.ReviewCommand("c") }},
		{Name: msg.T(dict.Dict.CommandReviewFileComment), Key: msg.S("Space v C"), run: func(a *State) []Effect { return a.ReviewCommand("C") }},
		{Name: msg.T(dict.Dict.CommandReviewThread), Key: msg.S("Space v t"), run: func(a *State) []Effect { return a.ReviewCommand("t") }},
		{Name: msg.T(dict.Dict.CommandReviewViewed), Key: msg.S("Space v v"), run: func(a *State) []Effect { return a.ReviewCommand("v") }},
		{Name: msg.T(dict.Dict.CommandReviewApprove), Key: msg.S("Space v A"), run: func(a *State) []Effect { return a.ReviewCommand("A") }},
		{Name: msg.T(dict.Dict.CommandReviewRequest), Key: msg.S("Space v R"), run: func(a *State) []Effect { return a.ReviewCommand("R") }},
		{Name: msg.T(dict.Dict.CommandReviewCommentOnly), Key: msg.S("Space v S"), run: func(a *State) []Effect { return a.ReviewCommand("S") }},
		{Name: msg.T(dict.Dict.CommandReviewCopyURL), Key: msg.S("Space v y"), run: func(a *State) []Effect { return a.ReviewCommand("y") }},
		{Name: msg.T(dict.Dict.CommandReviewOpenURL), Key: msg.S("Space v o"), run: func(a *State) []Effect { return a.ReviewCommand("o") }},
		{Name: msg.T(dict.Dict.CommandTreeRefresh), Key: msg.S("R"), run: func(a *State) []Effect { a.explorer.Refresh(); return nil }},
		{Name: msg.T(dict.Dict.CommandTreeNewFile), Key: msg.S("a"), run: func(a *State) []Effect { return a.explored(a.explorer.NewFileHere()) }},
		{Name: msg.T(dict.Dict.CommandTreeNewFolder), Key: msg.S("A"), run: func(a *State) []Effect { return a.explored(a.explorer.NewFolderHere()) }},
		{Name: msg.T(dict.Dict.CommandTreeRename), Key: msg.S("r"), run: func(a *State) []Effect { return a.explored(a.explorer.Rename()) }},
		{Name: msg.T(dict.Dict.CommandTreeDelete), Key: msg.S("d"), run: func(a *State) []Effect { return a.explored(a.explorer.Delete()) }},
		{Name: msg.T(dict.Dict.CommandTheme), Key: msg.T(dict.Dict.CommandThemeKey), run: func(a *State) []Effect { return a.themePicker() }},
		{Name: msg.T(dict.Dict.CommandReloadConfig), Key: msg.S("Space o r"), run: func(a *State) []Effect { a.reloadConfig(); return nil }},
		{Name: msg.T(dict.Dict.CommandQuit), Key: msg.S("Ctrl+Q / Space q q"), run: func(a *State) []Effect { return a.Quit() }},
	}
}
