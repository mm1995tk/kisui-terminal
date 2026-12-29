package dict

// This file has the strings about working with a coding agent: the IDE integration, the
// content sent to it, its proposals, and what it points at, marks and tours.

import "fmt"

func (d Dict) AgentNotFound(command string) string {
	return d.pick({
		ja: fmt.Sprintf("%s が見つかりません", command),
		en: fmt.Sprintf("%s not found", command),
	})
}

func (d Dict) AgentContextDiagnostics() string { return d.pick(same("Diagnostics")) }

func (d Dict) AgentContextElided(n int) string {
	return d.pick({
		ja: fmt.Sprintf("… 残り %d 行を省略", n),
		en: fmt.Sprintf("… %d more lines omitted", n),
	})
}

func (d Dict) AgentContextLines(first, last, total int) string {
	return d.pick({
		ja: fmt.Sprintf(" %d-%d / %d 行", first, last, total),
		en: fmt.Sprintf(" %d-%d / %d lines", first, last, total),
	})
}

func (d Dict) AgentContextSaveFirst() string {
	return d.pick({
		ja: "保存済みのファイルを開いてください",
		en: "Open a saved file",
	})
}

func (d Dict) AgentContextTitle() string   { return d.pick(same(" Content to send to the agent")) }
func (d Dict) AgentContextKeys() string    { return d.pick(same("Enter:paste  Esc:cancel")) }
func (d Dict) PointHint() string           { return d.pick(same("Esc:close")) }
func (d Dict) PointTitle() string          { return d.pick(same(" AI ")) }
func (d Dict) TourKeyEnd() string          { return d.pick(same("q:end")) }
func (d Dict) TourKeyNext() string         { return d.pick(same("n:next")) }
func (d Dict) TourKeyPrev() string         { return d.pick(same("p:prev")) }
func (d Dict) TourStatus(at, n int) string { return d.pick(same(fmt.Sprintf("TOUR %d/%d", at, n))) }
func (d Dict) TourTitle(at, n int) string  { return d.pick(same(fmt.Sprintf(" Tour %d/%d ", at, n))) }

func (d Dict) MarkCleared(n int) string {
	return d.pick({
		ja: fmt.Sprintf("印を %d 個消しました", n),
		en: fmt.Sprintf("Removed %d marks", n),
	})
}

func (d Dict) MarkHint() string {
	return d.pick(same(" ]m:next mark  [m:prev mark  Space k d:done (remove)  Space k l:list"))
}
func (d Dict) MarkListTitle() string { return d.pick(same("Marks")) }

func (d Dict) MarkNone() string {
	return d.pick({
		ja: "印はありません",
		en: "No marks",
	})
}

func (d Dict) MarkNoneFile() string {
	return d.pick({
		ja: "このファイルに印はありません",
		en: "No marks in this file",
	})
}

func (d Dict) MarkNoneLine() string {
	return d.pick({
		ja: "この行に印はありません",
		en: "No mark on this line",
	})
}

func (d Dict) MarkRemoved() string {
	return d.pick({
		ja: "印を消しました",
		en: "Removed the mark",
	})
}

func (d Dict) MarkSaveFail(err error) string {
	return d.pick({
		ja: fmt.Sprintf("印を保存できません: %s", err),
		en: fmt.Sprintf("Cannot save the marks: %s", err),
	})
}

func (d Dict) IDEBadArgs(err error) string {
	return d.pick({
		ja: fmt.Sprintf("引数を解釈できません: %v", err),
		en: fmt.Sprintf("Cannot parse the arguments: %v", err),
	})
}

func (d Dict) IDECantOpen(path string) string {
	return d.pick({
		ja: fmt.Sprintf("開けませんでした: %s", path),
		en: fmt.Sprintf("Could not open: %s", path),
	})
}

func (d Dict) IDECantSave(reason fmt.Stringer) string {
	return d.pick({
		ja: fmt.Sprintf("保存できませんでした: %s", reason),
		en: fmt.Sprintf("Could not save: %s", reason),
	})
}

func (d Dict) IDENeedPaths() string {
	return d.pick({
		ja: "old_file_path と new_file_path が必要です",
		en: "old_file_path and new_file_path are required",
	})
}

func (d Dict) IDENoFile(path string) string {
	return d.pick({
		ja: fmt.Sprintf("ファイルがありません: %s", path),
		en: fmt.Sprintf("File not found: %s", path),
	})
}

func (d Dict) IDENoFilePath() string {
	return d.pick({
		ja: "filePath がありません",
		en: "filePath is missing",
	})
}

func (d Dict) IDESent(path string) string {
	return d.pick({
		ja: fmt.Sprintf("エージェントへ送りました: %s", path),
		en: fmt.Sprintf("Sent to the agent: %s", path),
	})
}

func (d Dict) IDEUnknownTool(tool string) string {
	return d.pick({
		ja: fmt.Sprintf("不明なツール: %s", tool),
		en: fmt.Sprintf("Unknown tool: %s", tool),
	})
}

func (d Dict) ProposalAccepted(path string) string {
	return d.pick({
		ja: fmt.Sprintf("承認しました: %s", path),
		en: fmt.Sprintf("Accepted: %s", path),
	})
}

func (d Dict) ProposalDecided(path string) string {
	return d.pick({
		ja: fmt.Sprintf("Claude Code 側で決まったので差分を閉じました: %s", path),
		en: fmt.Sprintf("Closed the diff because it was decided on the Claude Code side: %s", path),
	})
}

func (d Dict) ProposalNoChange() string {
	return d.pick({
		ja: "(変更はありません)",
		en: "(no changes)",
	})
}

func (d Dict) ProposalRejected(path string) string {
	return d.pick({
		ja: fmt.Sprintf("却下しました: %s", path),
		en: fmt.Sprintf("Rejected: %s", path),
	})
}

func (d Dict) ProposalTitle(path string) string {
	return d.pick(same(fmt.Sprintf(" Agent change: %s", path)))
}
func (d Dict) ProposalKeys() string { return d.pick(same("y:apply  n:reject")) }

func (d Dict) ProposalWaiting(n int) string {
	return d.pick({
		ja: fmt.Sprintf(" 他 %d 件待ち", n),
		en: fmt.Sprintf(" %d more waiting", n),
	})
}
