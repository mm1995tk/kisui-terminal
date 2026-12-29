package dict

// diff is the strings about diff mode.
var diff = table{
	"gd.side.readonly": {
		ja: "  右側（HEAD）は読み取り専用です",
		en: "  The right side (HEAD) is read-only",
	},
	"gd.layout.unified": same("unified"),
	"gd.layout.split":   same("split"),
	"gd.nobranchprhead": {
		ja: "このブランチにはプルリクエストが無いので、比べられるのは HEAD ← 作業ツリーだけです",
		en: "This branch has no pull request, so only HEAD ← working tree can be compared",
	},
	"gd.readonly": {
		ja: "右側は HEAD なので編集できません。Space g x（CHANGES では x）で作業ツリーに切り替えられます",
		en: "The right side is HEAD and cannot be edited. Space g x (x in CHANGES) switches to the working tree",
	},
	"gd.readonlyleft": {
		ja: "左側（変更前）は編集できません。右側へは Space w l で移れます",
		en: "The left side (before the change) cannot be edited. Move to the right side with Space w l",
	},
	"gd.noleft": {
		ja: "左側があるのは、ベースにあるファイルを左右に並べた差分だけです（s で並べ方を切り替えられます）",
		en: "The left side is only in the side-by-side diff of a file that is in the base (s switches the layout)",
	},
	"gd.readonlyside": {
		ja: "（読み取り専用）",
		en: " (read-only)",
	},
	"gd.drift.ahead": {
		ja: "HEAD が %s と一致していません（%d commit 先・未 push）。HEAD の側を灰色にしています。push すると元に戻ります",
		en: "HEAD does not match %s (%d commit(s) ahead, not pushed). The HEAD side is gray. Pushing brings it back",
	},
	"gd.drift.behind": {
		ja: "HEAD が %s と一致していません（%d commit 遅れ）。HEAD の側を灰色にしています。pull すると元に戻ります",
		en: "HEAD does not match %s (%d commit(s) behind). The HEAD side is gray. Pulling brings it back",
	},
	"gd.drift.diverged": {
		ja: "HEAD が %s と一致していません（%d commit 先・%d commit 遅れ：分かれています）。HEAD の側を灰色にしています。そろえると元に戻ります",
		en: "HEAD does not match %s (%d commit(s) ahead, %d behind: diverged). The HEAD side is gray. Syncing with it brings it back",
	},
	"gd.drift.pr": {
		ja: "HEAD が %s と一致していません（%d commit 先・%d commit 遅れ）。HEAD の側を灰色にしています。PR のブランチを checkout すると元に戻ります",
		en: "HEAD does not match %s (%d commit(s) ahead, %d behind). The HEAD side is gray. Checking out the pull request's branch brings it back",
	},
	"gd.readonlytag": {
		ja: "  HEAD・読み取り専用",
		en: "  HEAD · read-only",
	},
	"gd.askstash": {
		ja: "未コミットの変更を stash して切り替えますか？",
		en: "Stash the uncommitted changes and switch?",
	},
	"gd.side.editable": {
		ja: "  右側は編集・保存できます",
		en: "  The right side is editable and saveable",
	},
	"gd.bar.close":    same("Space g q:close"),
	"gd.bar.split":    same("  Click [split ⇄ unified]:switch"),
	"gd.bar.click":    same("  Click the right bar:jump there"),
	"gd.bar.list":     same("  j/k:move  Enter:open  s:split/unified  x:switch what is compared  r:reload  Tab:file tree  Esc:editor  ?:keys"),
	"gd.bar.pr":       same(" Space g q:close  Space g p:compare with the PR base  Space g x:switch what is compared"),
	"gd.bar.prreview": same(" Space g q:close  Space g h:compare with HEAD  Space g x:switch what is compared  Space v:review"),
	"gd.bar.review":   same(" (c:comment  C:file  t:thread  v:viewed  A/R/S:submit)"),
	"gd.cancelopen": {
		ja: "PR #%d を開くのをやめました",
		en: "Cancelled opening PR #%d",
	},
	"gd.cancelswitch": {
		ja: "PR #%d への切り替えを中止しました",
		en: "Cancelled switching to PR #%d",
	},
	"gd.checkout": {
		ja: "PR #%d をチェックアウトしています…",
		en: "Checking out PR #%d…",
	},
	"gd.closed": {
		ja: "差分モードを終了しました",
		en: "Left diff mode",
	},
	"gd.comparing": {
		ja: "   比較 ",
		en: "   Comparing ",
	},
	"gd.deleted": {
		ja: "削除されたファイルです: %s",
		en: "This file was deleted: %s",
	},
	"gd.discardcomments": {
		ja: "PR #%d の未送信コメントが %d 件あります。破棄して PR #%d を開きますか？",
		en: "PR #%d has %d unsent comments. Discard them and open PR #%d?",
	},
	"gd.discardwriting": {
		ja: "PR #%d に書いたもののうち、まだ送っていないものを破棄して、PR #%d を開きますか？",
		en: "Discard what you wrote for PR #%d and did not send, and open PR #%d?",
	},
	"gd.error": {
		ja: " エラー: ",
		en: " Error: ",
	},
	"gd.fetchingprs": {
		ja: "プルリクエストを取得しています…",
		en: "Fetching pull requests…",
	},
	"gd.findingpr": {
		ja: "プルリクエストを探しています…",
		en: "Looking for the pull request…",
	},
	"gd.loading": {
		ja: " 読み込み中…",
		en: " Loading…",
	},
	"gd.nobranchpr": {
		ja: "このブランチのプルリクエストが見つかりません。一覧から選んでください",
		en: "No pull request found for this branch. Choose one from the list",
	},
	"gd.nochanges": {
		ja: " 変更はありません",
		en: " No changes",
	},
	"gd.noopenprs": {
		ja: "オープンなプルリクエストはありません",
		en: "There are no open pull requests",
	},
	"gd.badpr": {
		ja: "gh から受け取ったプルリクエストの base のブランチか head のコミットが使えない形です",
		en: "The pull request from gh has a base branch or head commit that cannot be used",
	},
	"gd.nopr": {
		ja: "プルリクエストが選ばれていません",
		en: "No pull request is selected",
	},
	"gd.prbase": {
		ja: "（PR の base）← ",
		en: " (PR base) ← ",
	},
	"gd.prs": same("Pull requests"),
	"gd.pulled": {
		ja: "git pull が終わりました",
		en: "git pull has finished",
	},
	"gd.pulling": {
		ja: "git pull しています…",
		en: "Running git pull…",
	},
	"gd.saveswitch": {
		ja: "未保存のファイルが %d 個あります。保存してから PR #%d に切り替えてください",
		en: "There are %d unsaved files. Save them, then switch to PR #%d",
	},
	"gd.untrustedswitch": {
		ja: "このフォルダは信頼していないので、PR #%d のブランチに切り替えません。Space o f で信頼してから PR を開き直してください",
		en: "The folder is not trusted, so the editor does not switch to the branch of PR #%d. Trust it with Space o f, then open the PR again",
	},
	"gd.stashed": {
		ja: "%s（変更は stash の「shijimi: PR #%d に切り替える前の変更」にあります）",
		en: "%s (your changes are in the stash \"shijimi: changes before switching to PR #%d\")",
	},
	"gd.stashmsg": {
		ja: "shijimi: PR #%d に切り替える前の変更",
		en: "shijimi: changes before switching to PR #%d",
	},
	"gd.switched": {
		ja: "PR #%d のブランチ %s に切り替えました",
		en: "Switched to PR #%d (branch %s)",
	},
	"gd.usage": {
		ja: "使い方: :gitdiff [on|off|head|pr|pr-head|cycle|split|unified]",
		en: "Usage: :gitdiff [on|off|head|pr|pr-head|cycle|split|unified]",
	},
	"gd.worktree": {
		ja: "作業ツリー",
		en: "Working tree",
	},
	"gd.worktreebranch": {
		ja: "作業ツリー（%s）",
		en: "Working tree (%s)",
	},
}
