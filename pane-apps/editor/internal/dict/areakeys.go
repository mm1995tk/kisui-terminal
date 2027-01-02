package dict

// This file has the strings about the `?` lists: the keys of each place, and the mistakes
// in the keys of the settings.

import "fmt"

func (d Dict) KeyBottom() string              { return d.pick(same("Last row")) }
func (d Dict) KeyCardApply() string           { return d.pick(same("Apply the suggestion")) }
func (d Dict) KeyCardClose() string           { return d.pick(same("Close the card")) }
func (d Dict) KeyCardDelete() string          { return d.pick(same("Delete the unsent comment")) }
func (d Dict) KeyCardEdit() string            { return d.pick(same("Edit the comment")) }
func (d Dict) KeyCardGoTo() string            { return d.pick(same("Go to the line")) }
func (d Dict) KeyCardReopen() string          { return d.pick(same("Reopen the thread")) }
func (d Dict) KeyCardReply() string           { return d.pick(same("Reply")) }
func (d Dict) KeyCardResolve() string         { return d.pick(same("Resolve the thread")) }
func (d Dict) KeyCardTitle() string           { return d.pick(same(" Card keys")) }
func (d Dict) KeyChangesOpen() string         { return d.pick(same("Open (folder: open or close)")) }
func (d Dict) KeyChangesPeek() string         { return d.pick(same("Open (folder: expand)")) }
func (d Dict) KeyChangesReload() string       { return d.pick(same("Reload")) }
func (d Dict) KeyChangesSplit() string        { return d.pick(same("Split / unified")) }
func (d Dict) KeyChangesTitle() string        { return d.pick(same(" CHANGES keys")) }
func (d Dict) KeyChangesTree() string         { return d.pick(same("Go to the file tree")) }
func (d Dict) KeyDown() string                { return d.pick(same("Down")) }
func (d Dict) KeyFindGo() string              { return d.pick(same("Go")) }
func (d Dict) KeyHalfDown() string            { return d.pick(same("Half a screen down")) }
func (d Dict) KeyHalfUp() string              { return d.pick(same("Half a screen up")) }
func (d Dict) KeyHelp() string                { return d.pick(same("Show or close this list")) }
func (d Dict) KeyInsertComment() string       { return d.pick(same("Toggle comment")) }
func (d Dict) KeyInsertComplete() string      { return d.pick(same("Complete")) }
func (d Dict) KeyInsertDeleteToStart() string { return d.pick(same("Delete to the line start")) }
func (d Dict) KeyInsertDeleteWord() string    { return d.pick(same("Delete the previous word")) }
func (d Dict) KeyInsertLeft() string          { return d.pick(same("Left")) }
func (d Dict) KeyInsertLineEnd() string       { return d.pick(same("Line end")) }
func (d Dict) KeyInsertLineStart() string     { return d.pick(same("Line start")) }
func (d Dict) KeyInsertPaste() string         { return d.pick(same("Paste")) }
func (d Dict) KeyInsertRedo() string          { return d.pick(same("Redo")) }
func (d Dict) KeyInsertRight() string         { return d.pick(same("Right")) }
func (d Dict) KeyInsertTitle() string         { return d.pick(same(" Ctrl")) }
func (d Dict) KeyInsertUndo() string          { return d.pick(same("Undo")) }
func (d Dict) KeyPageDown() string            { return d.pick(same("A screen down")) }
func (d Dict) KeyPageUp() string              { return d.pick(same("A screen up")) }
func (d Dict) KeyProposalAccept() string      { return d.pick(same("Accept the change")) }
func (d Dict) KeyProposalReject() string      { return d.pick(same("Reject the change")) }
func (d Dict) KeyProposalTitle() string       { return d.pick(same(" Agent change keys")) }
func (d Dict) KeyScrollDown() string          { return d.pick(same("Scroll down")) }
func (d Dict) KeyScrollDown5() string         { return d.pick(same("Scroll down 5 rows")) }
func (d Dict) KeyScrollUp() string            { return d.pick(same("Scroll up")) }
func (d Dict) KeyScrollUp5() string           { return d.pick(same("Scroll up 5 rows")) }
func (d Dict) KeySearchCase() string          { return d.pick(same("Match case")) }
func (d Dict) KeySearchClose() string         { return d.pick(same("Close")) }
func (d Dict) KeySearchExclude() string       { return d.pick(same("Exclude / include")) }
func (d Dict) KeySearchNext() string          { return d.pick(same("Next field")) }
func (d Dict) KeySearchOpen() string          { return d.pick(same("Open")) }
func (d Dict) KeySearchPreserve() string      { return d.pick(same("Preserve case")) }
func (d Dict) KeySearchPrev() string          { return d.pick(same("Previous field")) }
func (d Dict) KeySearchRegex() string         { return d.pick(same("Regex")) }
func (d Dict) KeySearchReplaceAll() string    { return d.pick(same("Replace all")) }
func (d Dict) KeySearchReplaceOne() string    { return d.pick(same("Replace this line")) }
func (d Dict) KeySearchWord() string          { return d.pick(same("Whole word")) }
func (d Dict) KeySpace() string               { return d.pick(same("Space menu")) }
func (d Dict) KeyToEditor() string            { return d.pick(same("Back to the editor")) }
func (d Dict) KeyTourEnd() string             { return d.pick(same("End the tour")) }
func (d Dict) KeyTourNext() string            { return d.pick(same("Next stop")) }
func (d Dict) KeyTourPrev() string            { return d.pick(same("Previous stop")) }
func (d Dict) KeyTourTitle() string           { return d.pick(same(" Tour keys")) }
func (d Dict) KeyTop() string                 { return d.pick(same("First row")) }
func (d Dict) KeyTreeCopyAbs() string         { return d.pick(same("Copy the absolute path")) }
func (d Dict) KeyTreeCopyRel() string         { return d.pick(same("Copy the relative path")) }
func (d Dict) KeyTreeDelete() string          { return d.pick(same("Delete")) }
func (d Dict) KeyTreeNewFile() string         { return d.pick(same("New file")) }
func (d Dict) KeyTreeNewFolder() string       { return d.pick(same("New folder")) }
func (d Dict) KeyTreeNext() string            { return d.pick(same("CHANGES, or the editor")) }
func (d Dict) KeyTreeOpen() string            { return d.pick(same("Open (folder: open or close)")) }
func (d Dict) KeyTreeParent() string          { return d.pick(same("Collapse, or go to the parent")) }
func (d Dict) KeyTreePeek() string            { return d.pick(same("Preview (folder: expand)")) }
func (d Dict) KeyTreeRefresh() string         { return d.pick(same("Refresh the tree")) }
func (d Dict) KeyTreeRename() string          { return d.pick(same("Rename")) }
func (d Dict) KeyTreeTitle() string           { return d.pick(same(" File tree keys")) }
func (d Dict) KeyUp() string                  { return d.pick(same("Up")) }

func (d Dict) ConfigBadKey(section, key string) string {
	return d.pick({
		ja: fmt.Sprintf("[%s] のキー名が正しくありません: %q（無視します）", section, key),
		en: fmt.Sprintf("Invalid key name in [%s]: %q (ignored)", section, key),
	})
}

func (d Dict) ConfigMoreKeys(n int) string {
	return d.pick({
		ja: fmt.Sprintf("（ほか %d 件）", n),
		en: fmt.Sprintf(" (and %d more)", n),
	})
}

func (d Dict) ConfigUnknownCommand(section, key, command string) string {
	return d.pick({
		ja: fmt.Sprintf("[%s] %q = %q は知らないコマンドです（そのキーは既定のまま動かします）", section, key, command),
		en: fmt.Sprintf("Unknown command in [%s] %q = %q (the key keeps its default)", section, key, command),
	})
}
