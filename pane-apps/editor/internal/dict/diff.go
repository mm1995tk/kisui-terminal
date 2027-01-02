package dict

// This file has the strings about diff mode.

import "fmt"

func (d Dict) DiffSideReadOnly() string {
	return d.pick({
		ja: "  右側（HEAD）は読み取り専用です",
		en: "  The right side (HEAD) is read-only",
	})
}

func (d Dict) DiffLayoutUnified() string { return d.pick(same("unified")) }
func (d Dict) DiffLayoutSplit() string   { return d.pick(same("split")) }

func (d Dict) DiffNoBranchPRHead() string {
	return d.pick({
		ja: "このブランチにはプルリクエストが無いので、比べられるのは HEAD ← 作業ツリーだけです",
		en: "This branch has no pull request, so only HEAD ← working tree can be compared",
	})
}

func (d Dict) DiffReadOnly() string {
	return d.pick({
		ja: "右側は HEAD なので編集できません。Space g x（CHANGES では x）で作業ツリーに切り替えられます",
		en: "The right side is HEAD and cannot be edited. Space g x (x in CHANGES) switches to the working tree",
	})
}

func (d Dict) DiffReadOnlyLeft() string {
	return d.pick({
		ja: "左側（変更前）は編集できません。右側へは Space w l で移れます",
		en: "The left side (before the change) cannot be edited. Move to the right side with Space w l",
	})
}

func (d Dict) DiffNoLeft() string {
	return d.pick({
		ja: "左側があるのは、ベースにあるファイルを左右に並べた差分だけです（s で並べ方を切り替えられます）",
		en: "The left side is only in the side-by-side diff of a file that is in the base (s switches the layout)",
	})
}

func (d Dict) DiffReadOnlySide() string {
	return d.pick({
		ja: "（読み取り専用）",
		en: " (read-only)",
	})
}

func (d Dict) DiffDriftAhead(ref string, ahead int) string {
	return d.pick({
		ja: fmt.Sprintf("HEAD が %s と一致していません（%d commit 先・未 push）。HEAD の側を灰色にしています。push すると元に戻ります", ref, ahead),
		en: fmt.Sprintf("HEAD does not match %s (%d commit(s) ahead, not pushed). The HEAD side is gray. Pushing brings it back", ref, ahead),
	})
}

func (d Dict) DiffDriftBehind(ref string, behind int) string {
	return d.pick({
		ja: fmt.Sprintf("HEAD が %s と一致していません（%d commit 遅れ）。HEAD の側を灰色にしています。pull すると元に戻ります", ref, behind),
		en: fmt.Sprintf("HEAD does not match %s (%d commit(s) behind). The HEAD side is gray. Pulling brings it back", ref, behind),
	})
}

func (d Dict) DiffDriftDiverged(ref string, ahead, behind int) string {
	return d.pick({
		ja: fmt.Sprintf("HEAD が %s と一致していません（%d commit 先・%d commit 遅れ：分かれています）。HEAD の側を灰色にしています。そろえると元に戻ります", ref, ahead, behind),
		en: fmt.Sprintf("HEAD does not match %s (%d commit(s) ahead, %d behind: diverged). The HEAD side is gray. Syncing with it brings it back", ref, ahead, behind),
	})
}

func (d Dict) DiffDriftPR(ref string, ahead, behind int) string {
	return d.pick({
		ja: fmt.Sprintf("HEAD が %s と一致していません（%d commit 先・%d commit 遅れ）。HEAD の側を灰色にしています。PR のブランチを checkout すると元に戻ります", ref, ahead, behind),
		en: fmt.Sprintf("HEAD does not match %s (%d commit(s) ahead, %d behind). The HEAD side is gray. Checking out the pull request's branch brings it back", ref, ahead, behind),
	})
}

func (d Dict) DiffReadOnlyTag() string {
	return d.pick({
		ja: "  HEAD・読み取り専用",
		en: "  HEAD · read-only",
	})
}

func (d Dict) DiffAskStash() string {
	return d.pick({
		ja: "未コミットの変更を stash して切り替えますか？",
		en: "Stash the uncommitted changes and switch?",
	})
}

func (d Dict) DiffSideEditable() string {
	return d.pick({
		ja: "  右側は編集・保存できます",
		en: "  The right side is editable and saveable",
	})
}

func (d Dict) DiffBarClose() string { return d.pick(same("Space g q:close")) }
func (d Dict) DiffBarSplit() string { return d.pick(same("  Click [split ⇄ unified]:switch")) }
func (d Dict) DiffBarClick() string { return d.pick(same("  Click the right bar:jump there")) }
func (d Dict) DiffBarList() string {
	return d.pick(same("  j/k:move  Enter:open  s:split/unified  x:switch what is compared  r:reload  Tab:file tree  Esc:editor  ?:keys"))
}
func (d Dict) DiffBarPR() string {
	return d.pick(same(" Space g q:close  Space g p:compare with the PR base  Space g x:switch what is compared"))
}
func (d Dict) DiffBarPRReview() string {
	return d.pick(same(" Space g q:close  Space g h:compare with HEAD  Space g x:switch what is compared  Space v:review"))
}
func (d Dict) DiffBarReview() string {
	return d.pick(same(" (c:comment  C:file  t:thread  v:viewed  A/R/S:submit)"))
}

func (d Dict) DiffCancelOpen(pr int) string {
	return d.pick({
		ja: fmt.Sprintf("PR #%d を開くのをやめました", pr),
		en: fmt.Sprintf("Cancelled opening PR #%d", pr),
	})
}

func (d Dict) DiffCancelSwitch(pr int) string {
	return d.pick({
		ja: fmt.Sprintf("PR #%d への切り替えを中止しました", pr),
		en: fmt.Sprintf("Cancelled switching to PR #%d", pr),
	})
}

func (d Dict) DiffCheckout(pr int) string {
	return d.pick({
		ja: fmt.Sprintf("PR #%d をチェックアウトしています…", pr),
		en: fmt.Sprintf("Checking out PR #%d…", pr),
	})
}

func (d Dict) DiffClosed() string {
	return d.pick({
		ja: "差分モードを終了しました",
		en: "Left diff mode",
	})
}

func (d Dict) DiffComparing() string {
	return d.pick({
		ja: "   比較 ",
		en: "   Comparing ",
	})
}

func (d Dict) DiffDeleted(path string) string {
	return d.pick({
		ja: fmt.Sprintf("削除されたファイルです: %s", path),
		en: fmt.Sprintf("This file was deleted: %s", path),
	})
}

func (d Dict) DiffDiscardComments(pr, n, next int) string {
	return d.pick({
		ja: fmt.Sprintf("PR #%d の未送信コメントが %d 件あります。破棄して PR #%d を開きますか？", pr, n, next),
		en: fmt.Sprintf("PR #%d has %d unsent comments. Discard them and open PR #%d?", pr, n, next),
	})
}

func (d Dict) DiffDiscardWriting(pr, next int) string {
	return d.pick({
		ja: fmt.Sprintf("PR #%d に書いたもののうち、まだ送っていないものを破棄して、PR #%d を開きますか？", pr, next),
		en: fmt.Sprintf("Discard what you wrote for PR #%d and did not send, and open PR #%d?", pr, next),
	})
}

func (d Dict) DiffError() string {
	return d.pick({
		ja: " エラー: ",
		en: " Error: ",
	})
}

func (d Dict) DiffFetchingPRs() string {
	return d.pick({
		ja: "プルリクエストを取得しています…",
		en: "Fetching pull requests…",
	})
}

func (d Dict) DiffFindingPR() string {
	return d.pick({
		ja: "プルリクエストを探しています…",
		en: "Looking for the pull request…",
	})
}

func (d Dict) DiffLoading() string {
	return d.pick({
		ja: " 読み込み中…",
		en: " Loading…",
	})
}

func (d Dict) DiffNoBranchPR() string {
	return d.pick({
		ja: "このブランチのプルリクエストが見つかりません。一覧から選んでください",
		en: "No pull request found for this branch. Choose one from the list",
	})
}

func (d Dict) DiffNoChanges() string {
	return d.pick({
		ja: " 変更はありません",
		en: " No changes",
	})
}

func (d Dict) DiffNoOpenPRs() string {
	return d.pick({
		ja: "オープンなプルリクエストはありません",
		en: "There are no open pull requests",
	})
}

func (d Dict) DiffBadPR() string {
	return d.pick({
		ja: "gh から受け取ったプルリクエストの base のブランチか head のコミットが使えない形です",
		en: "The pull request from gh has a base branch or head commit that cannot be used",
	})
}

func (d Dict) DiffNoPR() string {
	return d.pick({
		ja: "プルリクエストが選ばれていません",
		en: "No pull request is selected",
	})
}

func (d Dict) DiffPRBase() string {
	return d.pick({
		ja: "（PR の base）← ",
		en: " (PR base) ← ",
	})
}

func (d Dict) DiffPRs() string { return d.pick(same("Pull requests")) }

func (d Dict) DiffPulled() string {
	return d.pick({
		ja: "git pull が終わりました",
		en: "git pull has finished",
	})
}

func (d Dict) DiffPulling() string {
	return d.pick({
		ja: "git pull しています…",
		en: "Running git pull…",
	})
}

func (d Dict) DiffSaveSwitch(n, pr int) string {
	return d.pick({
		ja: fmt.Sprintf("未保存のファイルが %d 個あります。保存してから PR #%d に切り替えてください", n, pr),
		en: fmt.Sprintf("There are %d unsaved files. Save them, then switch to PR #%d", n, pr),
	})
}

func (d Dict) DiffUntrustedSwitch(pr int) string {
	return d.pick({
		ja: fmt.Sprintf("このフォルダは信頼していないので、PR #%d のブランチに切り替えません。Space o f で信頼してから PR を開き直してください", pr),
		en: fmt.Sprintf("The folder is not trusted, so the editor does not switch to the branch of PR #%d. Trust it with Space o f, then open the PR again", pr),
	})
}

func (d Dict) DiffStashed(err error, pr int) string {
	return d.pick({
		ja: fmt.Sprintf("%s（変更は stash の「shijimi: PR #%d に切り替える前の変更」にあります）", err, pr),
		en: fmt.Sprintf("%s (your changes are in the stash \"shijimi: changes before switching to PR #%d\")", err, pr),
	})
}

func (d Dict) DiffStashMsg(pr int) string {
	return d.pick({
		ja: fmt.Sprintf("shijimi: PR #%d に切り替える前の変更", pr),
		en: fmt.Sprintf("shijimi: changes before switching to PR #%d", pr),
	})
}

func (d Dict) DiffSwitched(pr int, branch string) string {
	return d.pick({
		ja: fmt.Sprintf("PR #%d のブランチ %s に切り替えました", pr, branch),
		en: fmt.Sprintf("Switched to PR #%d (branch %s)", pr, branch),
	})
}

func (d Dict) DiffUsage() string {
	return d.pick({
		ja: "使い方: :gitdiff [on|off|head|pr|pr-head|cycle|split|unified]",
		en: "Usage: :gitdiff [on|off|head|pr|pr-head|cycle|split|unified]",
	})
}

func (d Dict) DiffWorktree() string {
	return d.pick({
		ja: "作業ツリー",
		en: "Working tree",
	})
}

func (d Dict) DiffWorktreeBranch(branch string) string {
	return d.pick({
		ja: fmt.Sprintf("作業ツリー（%s）", branch),
		en: fmt.Sprintf("Working tree (%s)", branch),
	})
}
