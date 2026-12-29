package dict

// review is the strings about the review of a pull request.
var review = table{
	"rv.applysuggestion": same("  s:apply suggestion"),
	"rv.commentadded": {
		ja: "コメントを追加しました。Space v A / R / S で送信します",
		en: "Added the comment. Submit with Space v A / R / S",
	},
	"rv.commentlabel": same("Comment: "),
	"rv.dayago": {
		ja: "%d 日前",
		en: "%d d ago",
	},
	"rv.deletedunsent": {
		ja: "未送信のコメントを削除しました",
		en: "Deleted the unsent comment",
	},
	"rv.editlabel":     same("Edit comment: "),
	"rv.event.approve": same("Approve"),
	"rv.event.comment": same("Comment only"),
	"rv.event.request": same("Request changes"),
	"rv.filecommentadded": {
		ja: "ファイルへのコメントを追加しました。Space v A / R / S で送信します",
		en: "Added the file comment. Submit with Space v A / R / S",
	},
	"rv.filecommentlabel": same("Comment on the file: "),
	"rv.filethreadcount": {
		ja: "  ● ファイルへのコメント %d",
		en: "  ● %d file comments",
	},
	"rv.hint.input":     same("Ctrl+Enter:send  Enter:newline  Esc:cancel"),
	"rv.hint.inputsugg": same("Ctrl+Enter:send  Enter:newline  Ctrl+S:suggestion  Esc:cancel"),
	"rv.hint.own":       same("r:edit  x:delete  Enter:go to line  Esc:close  ?:keys"),
	"rv.hint.reply1":    same("r:reply  x:"),
	"rv.hint.reply2":    same("  Enter:go to line  Esc:close  ?:keys"),
	"rv.hourago": {
		ja: "%d 時間前",
		en: "%d h ago",
	},
	"rv.inputcancelled": {
		ja: "入力を取り消しました",
		en: "Cancelled the input",
	},
	"rv.item.approve":     same("Approve and submit"),
	"rv.item.comment":     same("Comment on a line / range"),
	"rv.item.commentonly": same("Submit as comments only"),
	"rv.item.copyurl":     same("Copy the PR URL"),
	"rv.item.openurl":     same("Open the PR in the external browser"),
	"rv.urlcopied": {
		ja: "PR の URL をコピーしました: %s",
		en: "Copied the PR URL: %s",
	},
	"rv.sshcopied": {
		ja: "SSH 先なので URL をコピーした: %s",
		en: "Over SSH, so copied the URL instead of opening it: %s",
	},
	"rv.openfailedcopied": {
		ja: "開けなかったので URL をコピーした: %s",
		en: "Could not open it, so copied the URL: %s",
	},
	"rv.item.filecomment": same("Comment on the file"),
	"rv.item.request":     same("Request changes and submit"),
	"rv.item.thread":      same("Open the thread"),
	"rv.item.viewed":      same("Mark / unmark as viewed"),
	"rv.justnow": {
		ja: "たった今",
		en: "just now",
	},
	"rv.left": {
		ja: "左",
		en: "Left",
	},
	"rv.line": {
		ja: "%s %d 行目",
		en: "%s line %d",
	},
	"rv.lineof": {
		ja: "%s の %d 行目",
		en: "%s, line %d",
	},
	"rv.localchanged": {
		ja: "このファイルは手元で変更があるため、行にコメントできません",
		en: "This file has local changes, so you cannot comment on its lines",
	},
	"rv.localdiff": {
		ja: "  ✎ 手元で変更あり（PR の最新コミットと違う）",
		en: "  ✎ Changed locally (differs from the PR's latest commit)",
	},
	"rv.markdownok": {
		ja: "Markdown で書けます",
		en: "You can write Markdown",
	},
	"rv.minago": {
		ja: "%d 分前",
		en: "%d min ago",
	},
	"rv.needbody": {
		ja: "本文かコメントを書いてから送信してください",
		en: "Write a body or a comment before submitting",
	},
	"rv.needchanged": {
		ja: "PR で変更されたファイルを開いてください",
		en: "Open a file changed in the PR",
	},
	"rv.needpr": {
		ja: "レビューは PR の base と比べているときに使えます（Space g p）",
		en: "Review is available while comparing with the PR base (Space g p)",
	},
	"rv.nocomments": {
		ja: "このファイルにコメントはありません",
		en: "This file has no comments",
	},
	"rv.nolinefile": {
		ja: "コメントの行がファイルにありません",
		en: "The commented line is not in the file",
	},
	"rv.openfile": {
		ja: "ファイルを開いてください",
		en: "Open a file",
	},
	"rv.outdated": {
		ja: "古いコメント",
		en: "Outdated comment",
	},
	"rv.outofdiff": {
		ja: "GitHub では差分の周り（変更の前後 3 行まで）にしかコメントできません",
		en: "GitHub only allows comments near the diff (up to 3 lines around a change)",
	},
	"rv.outofdiff.near": {
		ja: "コメントできるのは差分の周り（変更の前後 3 行まで）だけです",
		en: "Comments go only near the diff (up to 3 lines around a change)",
	},
	"rv.preview": same(" Preview"),
	"rv.range": {
		ja: "%s %d〜%d 行目",
		en: "%s lines %d-%d",
	},
	"rv.rangeof": {
		ja: "%s の %d〜%d 行目",
		en: "%s, lines %d-%d",
	},
	"rv.reopened": {
		ja: "未解決に戻しました",
		en: "Reopened",
	},
	"rv.replied": {
		ja: "返信しました",
		en: "Replied",
	},
	"rv.replying": {
		ja: "返信を送信しています…",
		en: "Sending the reply…",
	},
	"rv.replylabel": same("Reply: "),
	"rv.resolve":    same("resolve"),
	"rv.resolved": {
		ja: "解決しました",
		en: "Resolved",
	},
	"rv.resolvedtag": {
		ja: "  解決済み",
		en: "  Resolved",
	},
	"rv.right": {
		ja: "右",
		en: "Right",
	},
	"rv.selectline": {
		ja: "エディタで行を選んでからコメントしてください",
		en: "Select a line in the editor, then comment",
	},
	"rv.submitprompt": {
		ja: "レビューを送信（%s、コメント %d 件）: 本文（空でも可）",
		en: "Submit review (%s, %d comments): body (may be empty)",
	},
	"rv.submitted": {
		ja: "レビューを送信しました（%s）",
		en: "Submitted the review (%s)",
	},
	"rv.submitting": {
		ja: "レビューを送信しています…",
		en: "Submitting the review…",
	},
	"rv.suggapplied": {
		ja: "suggestion を適用して保存しました: %s",
		en: "Applied the suggestion and saved: %s",
	},
	"rv.suggestonline": {
		ja: "suggestion は行へのコメントで使えます",
		en: "Suggestions can be used on line comments",
	},
	"rv.sugglocal": {
		ja: "このファイルは手元で変更があるため、suggestion を適用できません",
		en: "This file has local changes, so the suggestion cannot be applied",
	},
	"rv.suggunsaved": {
		ja: "未保存の変更があります。保存してから適用してください",
		en: "There are unsaved changes. Save before applying",
	},
	"rv.threadcount": {
		ja: "  ● コメント %d（行には表示しません。Space v t で一覧）",
		en: "  ● %d comments (not shown on lines; list with Space v t)",
	},
	"rv.unresolve": same("reopen"),
	"rv.unsaved": {
		ja: "未保存の変更があります。保存してからコメントしてください",
		en: "There are unsaved changes. Save before commenting",
	},
	"rv.unsent": {
		ja: "  未送信",
		en: "  Unsent",
	},
	"rv.viewed.nostate": {
		ja: "viewed を保存できません。この端末に保存する場所（状態のディレクトリ）が見つかりません",
		en: "Cannot keep the viewed mark: there is no place on this computer to save it (the state directory cannot be found)",
	},
	"rv.viewedoff": {
		ja: "viewed を外しました: %s",
		en: "Unmarked as viewed: %s",
	},
	"rv.viewedon": {
		ja: "viewed にしました: %s",
		en: "Marked as viewed: %s",
	},
	"rv.viewedon.local": {
		ja: "viewed にしました: %s（この端末に保存します。GitLab には共有されません）",
		en: "Marked as viewed: %s (kept on this computer: GitLab does not share the mark)",
	},
	"rv.viewedon.local.fj": {
		ja: "viewed にしました: %s（この端末に保存します。Forgejo の API には viewed がありません）",
		en: "Marked as viewed: %s (kept on this computer: the API of Forgejo does not have the mark)",
	},
	"rv.you": {
		ja: "あなた",
		en: "You",
	},
}
