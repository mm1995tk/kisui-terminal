package dict

// This file has the strings about the command palette and the line to go to.

func (d Dict) CommandDiffCycle() string {
	return d.pick(same("Diff: Switch what is compared (PR base ← working tree / PR base ← HEAD / HEAD ← working tree)"))
}
func (d Dict) CommandDiffPRHead() string { return d.pick(same("Diff: Compare HEAD with the PR base")) }
func (d Dict) CommandBack() string       { return d.pick(same("Edit: Back")) }
func (d Dict) CommandBuffers() string    { return d.pick(same("View: Open buffers")) }
func (d Dict) CommandCloseTab() string   { return d.pick(same("View: Close tab")) }
func (d Dict) CommandCodeAction() string {
	return d.pick(same("LSP: Code actions (quick fixes, refactorings)"))
}
func (d Dict) CommandCopyAbs() string     { return d.pick(same("File: Copy absolute path")) }
func (d Dict) CommandCopyAbsKey() string  { return d.pick(same("Space b Y / Y (file tree)")) }
func (d Dict) CommandCopyRel() string     { return d.pick(same("File: Copy relative path")) }
func (d Dict) CommandCopyRelKey() string  { return d.pick(same("Space b y / y (file tree)")) }
func (d Dict) CommandDefinition() string  { return d.pick(same("LSP: Go to definition")) }
func (d Dict) CommandDiagnostics() string { return d.pick(same("LSP: Diagnostics")) }
func (d Dict) CommandDiffChanges() string { return d.pick(same("Diff: Go to the changes list")) }
func (d Dict) CommandDiffHead() string {
	return d.pick(same("Diff: Compare the working tree with HEAD"))
}
func (d Dict) CommandDiffClose() string { return d.pick(same("Diff: Close diff mode")) }
func (d Dict) CommandDiffPR() string {
	return d.pick(same("Diff: Compare the working tree with the PR base"))
}
func (d Dict) CommandDiffPRPick() string {
	return d.pick(same("Diff: Pick a PR from the list and compare"))
}
func (d Dict) CommandDiffSplit() string   { return d.pick(same("Diff: Toggle split / unified view")) }
func (d Dict) CommandFind() string        { return d.pick(same("Edit: Find")) }
func (d Dict) CommandFocusTree() string   { return d.pick(same("View: Go to the file tree")) }
func (d Dict) CommandFormat() string      { return d.pick(same("LSP: Format")) }
func (d Dict) CommandForward() string     { return d.pick(same("Edit: Forward")) }
func (d Dict) CommandGoTo() string        { return d.pick(same("Edit: Go to line")) }
func (d Dict) PromptGoTo() string         { return d.pick(same("Go to line: ")) }
func (d Dict) CommandGoToKey() string     { return d.pick(same("<line> g")) }
func (d Dict) CommandGrep() string        { return d.pick(same("Search: Search / replace in the project")) }
func (d Dict) CommandHover() string       { return d.pick(same("LSP: Hover")) }
func (d Dict) CommandLSPRestart() string  { return d.pick(same("LSP: Restart the language server")) }
func (d Dict) CommandCloseAll() string    { return d.pick(same("File: Close all")) }
func (d Dict) CommandCloseOthers() string { return d.pick(same("File: Close others")) }
func (d Dict) CommandNewFile() string     { return d.pick(same("File: New file")) }
func (d Dict) CommandLastFile() string    { return d.pick(same("View: Last file")) }
func (d Dict) CommandSplit() string       { return d.pick(same("View: Split the editor")) }
func (d Dict) CommandSplitFocus() string  { return d.pick(same("View: Other editor pane")) }
func (d Dict) CommandSplitClose() string  { return d.pick(same("View: Close the split")) }
func (d Dict) CommandOpenFile() string    { return d.pick(same("File: Open file")) }
func (d Dict) CommandPreview() string {
	return d.pick(same("View: Toggle the Markdown preview (side by side → full width → closed)"))
}
func (d Dict) CommandQuit() string          { return d.pick(same("Quit")) }
func (d Dict) CommandRedo() string          { return d.pick(same("Edit: Redo")) }
func (d Dict) CommandReferences() string    { return d.pick(same("LSP: Show references")) }
func (d Dict) CommandReload() string        { return d.pick(same("File: Reload from disk")) }
func (d Dict) CommandReloadConfig() string  { return d.pick(same("Settings: Reload the config files")) }
func (d Dict) CommandRename() string        { return d.pick(same("LSP: Rename")) }
func (d Dict) CommandResetSizes() string    { return d.pick(same("View: Reset pane sizes")) }
func (d Dict) CommandResetSizesKey() string { return d.pick(same("= while resizing")) }
func (d Dict) CommandResize() string {
	return d.pick(same("View: Resize panes (sidebar, terminal, preview)"))
}
func (d Dict) CommandReviewApprove() string { return d.pick(same("Review: Approve and submit")) }
func (d Dict) CommandReviewComment() string { return d.pick(same("Review: Comment on a line / range")) }
func (d Dict) CommandReviewCommentOnly() string {
	return d.pick(same("Review: Submit as comments only"))
}
func (d Dict) CommandReviewFileComment() string { return d.pick(same("Review: Comment on the file")) }
func (d Dict) CommandReviewRequest() string {
	return d.pick(same("Review: Request changes and submit"))
}
func (d Dict) CommandReviewThread() string {
	return d.pick(same("Review: Open the thread on the cursor line"))
}
func (d Dict) CommandReviewViewed() string { return d.pick(same("Review: Mark / unmark as viewed")) }
func (d Dict) CommandSave() string         { return d.pick(same("File: Save")) }
func (d Dict) CommandSaveAll() string      { return d.pick(same("File: Save all")) }
func (d Dict) CommandSaveAs() string       { return d.pick(same("File: Save as")) }
func (d Dict) CommandSendContext() string {
	return d.pick(same("Agent: Send the current context to the terminal"))
}
func (d Dict) CommandSidebar() string       { return d.pick(same("View: Toggle the sidebar (file tree)")) }
func (d Dict) CommandSignature() string     { return d.pick(same("LSP: Signature help (show parameters)")) }
func (d Dict) CommandSymbols() string       { return d.pick(same("LSP: Symbols")) }
func (d Dict) CommandTerminal() string      { return d.pick(same("View: Toggle the terminal")) }
func (d Dict) CommandTheme() string         { return d.pick(same("Settings: Switch theme")) }
func (d Dict) CommandThemeKey() string      { return d.pick(same("Space o t")) }
func (d Dict) CommandToggleComment() string { return d.pick(same("Edit: Toggle line comment")) }
func (d Dict) CommandTreeDelete() string    { return d.pick(same("File tree: Delete")) }
func (d Dict) CommandTreeNewFile() string   { return d.pick(same("File tree: New file")) }
func (d Dict) CommandTreeNewFolder() string { return d.pick(same("File tree: New folder")) }
func (d Dict) CommandTreeRefresh() string   { return d.pick(same("File tree: Refresh")) }
func (d Dict) CommandTreeRename() string    { return d.pick(same("File tree: Rename")) }
func (d Dict) CommandUndo() string          { return d.pick(same("Edit: Undo")) }
func (d Dict) CommandWorkspaceSymbols() string {
	return d.pick(same("LSP: Search symbols in the project"))
}
func (d Dict) PaletteFilter() string   { return d.pick(same("Filter")) }
func (d Dict) PaletteGoToLine() string { return d.pick(same(" Go to line")) }

func (d Dict) PaletteNeedLine() string {
	return d.pick({
		ja: "行番号を入力してください",
		en: "Enter a line number",
	})
}

func (d Dict) PaletteNoMatch() string {
	return d.pick({
		ja: "  一致する項目はありません",
		en: "  No matching items",
	})
}

func (d Dict) PalettePlaceholder() string {
	return d.pick({
		ja: "ファイル名で検索  ( > コマンド   : 行番号 )",
		en: "Search by file name  ( > command   : line number )",
	})
}

func (d Dict) PaletteTypeName() string {
	return d.pick({
		ja: "名前を入力して検索",
		en: "Type a name to search",
	})
}

func (d Dict) CommandReviewCopyURL() string { return d.pick(same("Review: Copy the PR URL")) }
func (d Dict) CommandReviewOpenURL() string {
	return d.pick(same("Review: Open the PR in the external browser"))
}
