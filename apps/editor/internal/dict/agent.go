package dict

// agent is the strings about working with a coding agent: the IDE integration, the
// content sent to it, its proposals, and what it points at, marks and tours.
var agent = table{
	"acp.notfound": {
		ja: "%s が見つかりません",
		en: "%s not found",
	},
	"ctx.diagnostics": same("Diagnostics"),
	"ctx.elided": {
		ja: "… 残り %d 行を省略",
		en: "… %d more lines omitted",
	},
	"ctx.lines": {
		ja: " %d-%d / %d 行",
		en: " %d-%d / %d lines",
	},
	"ctx.savefirst": {
		ja: "保存済みのファイルを開いてください",
		en: "Open a saved file",
	},
	"ctx.title":     same(" Content to send to the agent"),
	"ctx.keys":      same("Enter:paste  Esc:cancel"),
	"point.hint":    same("Esc:close"),
	"point.title":   same(" AI "),
	"tour.key.end":  same("q:end"),
	"tour.key.next": same("n:next"),
	"tour.key.prev": same("p:prev"),
	"tour.status":   same("TOUR %d/%d"),
	"tour.title":    same(" Tour %d/%d "),
	"mark.cleared": {
		ja: "印を %d 個消しました",
		en: "Removed %d marks",
	},
	"mark.hint":       same(" ]m:next mark  [m:prev mark  Space k d:done (remove)  Space k l:list"),
	"mark.list.title": same("Marks"),
	"mark.none": {
		ja: "印はありません",
		en: "No marks",
	},
	"mark.nonefile": {
		ja: "このファイルに印はありません",
		en: "No marks in this file",
	},
	"mark.noneline": {
		ja: "この行に印はありません",
		en: "No mark on this line",
	},
	"mark.removed": {
		ja: "印を消しました",
		en: "Removed the mark",
	},
	"mark.savefail": {
		ja: "印を保存できません: %s",
		en: "Cannot save the marks: %s",
	},
	"ide.badargs": {
		ja: "引数を解釈できません: %v",
		en: "Cannot parse the arguments: %v",
	},
	"ide.cantopen": {
		ja: "開けませんでした: %s",
		en: "Could not open: %s",
	},
	"ide.cantsave": {
		ja: "保存できませんでした: %s",
		en: "Could not save: %s",
	},
	"ide.needpaths": {
		ja: "old_file_path と new_file_path が必要です",
		en: "old_file_path and new_file_path are required",
	},
	"ide.nofile": {
		ja: "ファイルがありません: %s",
		en: "File not found: %s",
	},
	"ide.nofilepath": {
		ja: "filePath がありません",
		en: "filePath is missing",
	},
	"ide.sent": {
		ja: "エージェントへ送りました: %s",
		en: "Sent to the agent: %s",
	},
	"ide.unknowntool": {
		ja: "不明なツール: %s",
		en: "Unknown tool: %s",
	},
	"idep.accepted": {
		ja: "承認しました: %s",
		en: "Accepted: %s",
	},
	"idep.decided": {
		ja: "Claude Code 側で決まったので差分を閉じました: %s",
		en: "Closed the diff because it was decided on the Claude Code side: %s",
	},
	"idep.nochange": {
		ja: "(変更はありません)",
		en: "(no changes)",
	},
	"idep.rejected": {
		ja: "却下しました: %s",
		en: "Rejected: %s",
	},
	"idep.title": same(" Agent change: %s"),
	"idep.keys":  same("y:apply  n:reject"),
	"idep.waiting": {
		ja: " 他 %d 件待ち",
		en: " %d more waiting",
	},
}
