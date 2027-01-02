package dict

// This file has the strings about the Space tree.

func (d Dict) SpaceDiffCycle() string { return d.pick(same("Switch what is compared")) }
func (d Dict) WindowHint() string     { return d.pick(same(" Space w  Window")) }

func (d Dict) WindowAlready() string {
	return d.pick({
		ja: "すでに分割しています",
		en: "The editor is already split",
	})
}

func (d Dict) WindowNoSplit() string {
	return d.pick({
		ja: "分割していません",
		en: "The editor is not split",
	})
}

func (d Dict) WindowNoDiff() string {
	return d.pick({
		ja: "差分モードでは使えません",
		en: "Not available in diff mode",
	})
}

func (d Dict) WindowNarrow() string {
	return d.pick({
		ja: "狭すぎて分割できません",
		en: "Too narrow to split",
	})
}

func (d Dict) WindowNoFile() string {
	return d.pick({
		ja: "ファイルを開いてから分割してください",
		en: "Open a file before splitting",
	})
}

func (d Dict) WindowItemSplit() string       { return d.pick(same("Split")) }
func (d Dict) WindowItemLeft() string        { return d.pick(same("Left pane")) }
func (d Dict) WindowItemRight() string       { return d.pick(same("Right pane")) }
func (d Dict) WindowItemOther() string       { return d.pick(same("Other pane")) }
func (d Dict) WindowItemClose() string       { return d.pick(same("Close this pane")) }
func (d Dict) WindowItemOnly() string        { return d.pick(same("Only this pane")) }
func (d Dict) WindowItemResize() string      { return d.pick(same("Resize mode")) }
func (d Dict) WindowItemSidebar() string     { return d.pick(same("Toggle the file tree")) }
func (d Dict) SpaceBuffers() string          { return d.pick(same("Buffers")) }
func (d Dict) SpaceCommands() string         { return d.pick(same("Command list")) }
func (d Dict) SpaceCopy() string             { return d.pick(same("Copy")) }
func (d Dict) SpaceDiagnostics() string      { return d.pick(same("Diagnostics")) }
func (d Dict) SpaceDiffHead() string         { return d.pick(same("Compare with HEAD")) }
func (d Dict) SpaceDiffClose() string        { return d.pick(same("Close diff mode")) }
func (d Dict) SpaceDiffPR() string           { return d.pick(same("Compare with PR base")) }
func (d Dict) SpaceGrep() string             { return d.pick(same("Search in files")) }
func (d Dict) SpaceOpenFile() string         { return d.pick(same("Open file")) }
func (d Dict) SpacePasteAfter() string       { return d.pick(same("Paste (after)")) }
func (d Dict) SpaceYanks() string            { return d.pick(same("Yank history")) }
func (d Dict) SpacePasteBefore() string      { return d.pick(same("Paste (before)")) }
func (d Dict) SpacePreview() string          { return d.pick(same("Toggle preview")) }
func (d Dict) SpaceRename() string           { return d.pick(same("Rename")) }
func (d Dict) SpaceReview() string           { return d.pick(same("Review (PR)")) }
func (d Dict) SpaceWindow() string           { return d.pick(same("Window (split)")) }
func (d Dict) SpaceSendToAgent() string      { return d.pick(same("Send to agent")) }
func (d Dict) SpaceSymbols() string          { return d.pick(same("Symbols")) }
func (d Dict) SpaceWorkspaceSymbols() string { return d.pick(same("Project symbols")) }
func (d Dict) SpaceFiles() string            { return d.pick(same("Buffers and files")) }
func (d Dict) SpaceFilesTitle() string       { return d.pick(same(" Space b  Buffers and files")) }
func (d Dict) SpaceSave() string             { return d.pick(same("Save")) }
func (d Dict) SpaceSaveAs() string           { return d.pick(same("Save as")) }
func (d Dict) SpaceSaveAll() string          { return d.pick(same("Save all")) }
func (d Dict) SpaceNewFile() string          { return d.pick(same("New file")) }
func (d Dict) SpaceClose() string            { return d.pick(same("Close")) }
func (d Dict) SpaceCloseOthers() string      { return d.pick(same("Close others")) }
func (d Dict) SpaceCloseAll() string         { return d.pick(same("Close all")) }
func (d Dict) SpaceReload() string           { return d.pick(same("Reload from disk")) }
func (d Dict) SpaceCopyRel() string          { return d.pick(same("Copy relative path")) }
func (d Dict) SpaceCopyAbs() string          { return d.pick(same("Copy absolute path")) }
func (d Dict) SpaceLSP() string              { return d.pick(same("LSP")) }
func (d Dict) SpaceLSPTitle() string         { return d.pick(same(" Space l  LSP")) }
func (d Dict) SpaceMarks() string            { return d.pick(same("Marks")) }
func (d Dict) SpaceMarksTitle() string       { return d.pick(same(" Space k  Marks")) }
func (d Dict) SpaceMarksNext() string        { return d.pick(same("Next mark")) }
func (d Dict) SpaceMarksPrev() string        { return d.pick(same("Previous mark")) }
func (d Dict) SpaceMarksDone() string        { return d.pick(same("Done (remove the mark)")) }
func (d Dict) SpaceMarksClearFile() string   { return d.pick(same("Remove the marks of the file")) }
func (d Dict) SpaceMarksList() string        { return d.pick(same("List of marks")) }
func (d Dict) SpaceFormat() string           { return d.pick(same("Format")) }
func (d Dict) SpaceSignature() string        { return d.pick(same("Signature help")) }
func (d Dict) SpaceLSPRestart() string       { return d.pick(same("Restart language server")) }
func (d Dict) SpaceDiff() string             { return d.pick(same("Diff mode")) }
func (d Dict) SpaceDiffTitle() string        { return d.pick(same(" Space g  Diff mode")) }
func (d Dict) SpaceSettings() string         { return d.pick(same("Settings")) }
func (d Dict) SpaceSettingsTitle() string    { return d.pick(same(" Space o  Settings")) }
func (d Dict) SpaceTheme() string            { return d.pick(same("Switch theme")) }
func (d Dict) SpaceConfigReload() string     { return d.pick(same("Reload config")) }
func (d Dict) SpaceTrust() string            { return d.pick(same("Trust folder")) }
func (d Dict) SpaceQuit() string             { return d.pick(same("Quit")) }
func (d Dict) SpaceQuitTitle() string        { return d.pick(same(" Space q  Quit")) }
func (d Dict) SpaceQuitQuit() string         { return d.pick(same("Quit")) }
func (d Dict) SpaceQuitForce() string        { return d.pick(same("Quit without saving")) }
func (d Dict) SpaceQuitSaveAll() string      { return d.pick(same("Save all and quit")) }
func (d Dict) SpaceQuitRestart() string      { return d.pick(same("Restart in the newest version")) }
