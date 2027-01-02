package dict

// This file has the strings about the review of a pull request.

import "fmt"

func (d Dict) ReviewApplySuggestion() string { return d.pick(same("  s:apply suggestion")) }

func (d Dict) ReviewCommentAdded() string {
	return d.pick({
		ja: "コメントを追加しました。Space v A / R / S で送信します",
		en: "Added the comment. Submit with Space v A / R / S",
	})
}

func (d Dict) ReviewCommentLabel() string { return d.pick(same("Comment: ")) }

func (d Dict) DaysAgo(n int) string {
	return d.pick({
		ja: fmt.Sprintf("%d 日前", n),
		en: fmt.Sprintf("%d d ago", n),
	})
}

func (d Dict) ReviewDeletedUnsent() string {
	return d.pick({
		ja: "未送信のコメントを削除しました",
		en: "Deleted the unsent comment",
	})
}

func (d Dict) ReviewEditLabel() string    { return d.pick(same("Edit comment: ")) }
func (d Dict) ReviewEventApprove() string { return d.pick(same("Approve")) }
func (d Dict) ReviewEventComment() string { return d.pick(same("Comment only")) }
func (d Dict) ReviewEventRequest() string { return d.pick(same("Request changes")) }

func (d Dict) ReviewFileCommentAdded() string {
	return d.pick({
		ja: "ファイルへのコメントを追加しました。Space v A / R / S で送信します",
		en: "Added the file comment. Submit with Space v A / R / S",
	})
}

func (d Dict) ReviewFileCommentLabel() string { return d.pick(same("Comment on the file: ")) }

func (d Dict) ReviewFileThreadCount(n int) string {
	return d.pick({
		ja: fmt.Sprintf("  ● ファイルへのコメント %d", n),
		en: fmt.Sprintf("  ● %d file comments", n),
	})
}

func (d Dict) ReviewHintInput() string {
	return d.pick(same("Ctrl+Enter:send  Enter:newline  Esc:cancel"))
}
func (d Dict) ReviewHintInputSuggestion() string {
	return d.pick(same("Ctrl+Enter:send  Enter:newline  Ctrl+S:suggestion  Esc:cancel"))
}
func (d Dict) ReviewHintOwn() string {
	return d.pick(same("r:edit  x:delete  Enter:go to line  Esc:close  ?:keys"))
}
func (d Dict) ReviewHintReply1() string { return d.pick(same("r:reply  x:")) }
func (d Dict) ReviewHintReply2() string { return d.pick(same("  Enter:go to line  Esc:close  ?:keys")) }

func (d Dict) HoursAgo(n int) string {
	return d.pick({
		ja: fmt.Sprintf("%d 時間前", n),
		en: fmt.Sprintf("%d h ago", n),
	})
}

func (d Dict) ReviewInputCancelled() string {
	return d.pick({
		ja: "入力を取り消しました",
		en: "Cancelled the input",
	})
}

func (d Dict) ReviewItemApprove() string     { return d.pick(same("Approve and submit")) }
func (d Dict) ReviewItemComment() string     { return d.pick(same("Comment on a line / range")) }
func (d Dict) ReviewItemCommentOnly() string { return d.pick(same("Submit as comments only")) }
func (d Dict) ReviewItemCopyURL() string     { return d.pick(same("Copy the PR URL")) }
func (d Dict) ReviewItemOpenURL() string     { return d.pick(same("Open the PR in the external browser")) }

func (d Dict) ReviewURLCopied(url string) string {
	return d.pick({
		ja: fmt.Sprintf("PR の URL をコピーしました: %s", url),
		en: fmt.Sprintf("Copied the PR URL: %s", url),
	})
}

func (d Dict) ReviewSSHCopied(url string) string {
	return d.pick({
		ja: fmt.Sprintf("SSH 先なので URL をコピーした: %s", url),
		en: fmt.Sprintf("Over SSH, so copied the URL instead of opening it: %s", url),
	})
}

func (d Dict) ReviewOpenFailedCopied(url string) string {
	return d.pick({
		ja: fmt.Sprintf("開けなかったので URL をコピーした: %s", url),
		en: fmt.Sprintf("Could not open it, so copied the URL: %s", url),
	})
}

func (d Dict) ReviewItemFileComment() string { return d.pick(same("Comment on the file")) }
func (d Dict) ReviewItemRequest() string     { return d.pick(same("Request changes and submit")) }
func (d Dict) ReviewItemThread() string      { return d.pick(same("Open the thread")) }
func (d Dict) ReviewItemViewed() string      { return d.pick(same("Mark / unmark as viewed")) }

func (d Dict) JustNow() string {
	return d.pick({
		ja: "たった今",
		en: "just now",
	})
}

func (d Dict) ReviewLeftSide() string {
	return d.pick({
		ja: "左",
		en: "Left",
	})
}

func (d Dict) ReviewLine(side fmt.Stringer, line int) string {
	return d.pick({
		ja: fmt.Sprintf("%s %d 行目", side, line),
		en: fmt.Sprintf("%s line %d", side, line),
	})
}

func (d Dict) ReviewLineOf(file fmt.Stringer, line int) string {
	return d.pick({
		ja: fmt.Sprintf("%s の %d 行目", file, line),
		en: fmt.Sprintf("%s, line %d", file, line),
	})
}

func (d Dict) ReviewLocalChanged() string {
	return d.pick({
		ja: "このファイルは手元で変更があるため、行にコメントできません",
		en: "This file has local changes, so you cannot comment on its lines",
	})
}

func (d Dict) ReviewLocalDiff() string {
	return d.pick({
		ja: "  ✎ 手元で変更あり（PR の最新コミットと違う）",
		en: "  ✎ Changed locally (differs from the PR's latest commit)",
	})
}

func (d Dict) ReviewMarkdownOK() string {
	return d.pick({
		ja: "Markdown で書けます",
		en: "You can write Markdown",
	})
}

func (d Dict) MinutesAgo(n int) string {
	return d.pick({
		ja: fmt.Sprintf("%d 分前", n),
		en: fmt.Sprintf("%d min ago", n),
	})
}

func (d Dict) ReviewNeedBody() string {
	return d.pick({
		ja: "本文かコメントを書いてから送信してください",
		en: "Write a body or a comment before submitting",
	})
}

func (d Dict) ReviewNeedChanged() string {
	return d.pick({
		ja: "PR で変更されたファイルを開いてください",
		en: "Open a file changed in the PR",
	})
}

func (d Dict) ReviewNeedPR() string {
	return d.pick({
		ja: "レビューは PR の base と比べているときに使えます（Space g p）",
		en: "Review is available while comparing with the PR base (Space g p)",
	})
}

func (d Dict) ReviewNoComments() string {
	return d.pick({
		ja: "このファイルにコメントはありません",
		en: "This file has no comments",
	})
}

func (d Dict) ReviewNoLineFile() string {
	return d.pick({
		ja: "コメントの行がファイルにありません",
		en: "The commented line is not in the file",
	})
}

func (d Dict) ReviewOpenFile() string {
	return d.pick({
		ja: "ファイルを開いてください",
		en: "Open a file",
	})
}

func (d Dict) ReviewOutdated() string {
	return d.pick({
		ja: "古いコメント",
		en: "Outdated comment",
	})
}

func (d Dict) ReviewOutOfDiff() string {
	return d.pick({
		ja: "GitHub では差分の周り（変更の前後 3 行まで）にしかコメントできません",
		en: "GitHub only allows comments near the diff (up to 3 lines around a change)",
	})
}

func (d Dict) ReviewOutOfDiffNear() string {
	return d.pick({
		ja: "コメントできるのは差分の周り（変更の前後 3 行まで）だけです",
		en: "Comments go only near the diff (up to 3 lines around a change)",
	})
}

func (d Dict) ReviewPreview() string { return d.pick(same(" Preview")) }

func (d Dict) ReviewRange(side fmt.Stringer, first, last int) string {
	return d.pick({
		ja: fmt.Sprintf("%s %d〜%d 行目", side, first, last),
		en: fmt.Sprintf("%s lines %d-%d", side, first, last),
	})
}

func (d Dict) ReviewRangeOf(file fmt.Stringer, first, last int) string {
	return d.pick({
		ja: fmt.Sprintf("%s の %d〜%d 行目", file, first, last),
		en: fmt.Sprintf("%s, lines %d-%d", file, first, last),
	})
}

func (d Dict) ReviewReopened() string {
	return d.pick({
		ja: "未解決に戻しました",
		en: "Reopened",
	})
}

func (d Dict) ReviewReplied() string {
	return d.pick({
		ja: "返信しました",
		en: "Replied",
	})
}

func (d Dict) ReviewReplying() string {
	return d.pick({
		ja: "返信を送信しています…",
		en: "Sending the reply…",
	})
}

func (d Dict) ReviewReplyLabel() string { return d.pick(same("Reply: ")) }
func (d Dict) ReviewResolve() string    { return d.pick(same("resolve")) }

func (d Dict) ReviewResolved() string {
	return d.pick({
		ja: "解決しました",
		en: "Resolved",
	})
}

func (d Dict) ReviewResolvedTag() string {
	return d.pick({
		ja: "  解決済み",
		en: "  Resolved",
	})
}

func (d Dict) ReviewRightSide() string {
	return d.pick({
		ja: "右",
		en: "Right",
	})
}

func (d Dict) ReviewSelectLine() string {
	return d.pick({
		ja: "エディタで行を選んでからコメントしてください",
		en: "Select a line in the editor, then comment",
	})
}

func (d Dict) ReviewSubmitPrompt(verdict fmt.Stringer, n int) string {
	return d.pick({
		ja: fmt.Sprintf("レビューを送信（%s、コメント %d 件）: 本文（空でも可）", verdict, n),
		en: fmt.Sprintf("Submit review (%s, %d comments): body (may be empty)", verdict, n),
	})
}

func (d Dict) ReviewSubmitted(verdict fmt.Stringer) string {
	return d.pick({
		ja: fmt.Sprintf("レビューを送信しました（%s）", verdict),
		en: fmt.Sprintf("Submitted the review (%s)", verdict),
	})
}

func (d Dict) ReviewSubmitting() string {
	return d.pick({
		ja: "レビューを送信しています…",
		en: "Submitting the review…",
	})
}

func (d Dict) ReviewSuggestionApplied(path string) string {
	return d.pick({
		ja: fmt.Sprintf("suggestion を適用して保存しました: %s", path),
		en: fmt.Sprintf("Applied the suggestion and saved: %s", path),
	})
}

func (d Dict) ReviewSuggestOnLine() string {
	return d.pick({
		ja: "suggestion は行へのコメントで使えます",
		en: "Suggestions can be used on line comments",
	})
}

func (d Dict) ReviewSuggestionLocal() string {
	return d.pick({
		ja: "このファイルは手元で変更があるため、suggestion を適用できません",
		en: "This file has local changes, so the suggestion cannot be applied",
	})
}

func (d Dict) ReviewSuggestionUnsaved() string {
	return d.pick({
		ja: "未保存の変更があります。保存してから適用してください",
		en: "There are unsaved changes. Save before applying",
	})
}

func (d Dict) ReviewThreadCount(n int) string {
	return d.pick({
		ja: fmt.Sprintf("  ● コメント %d（行には表示しません。Space v t で一覧）", n),
		en: fmt.Sprintf("  ● %d comments (not shown on lines; list with Space v t)", n),
	})
}

func (d Dict) ReviewUnresolve() string { return d.pick(same("reopen")) }

func (d Dict) ReviewUnsaved() string {
	return d.pick({
		ja: "未保存の変更があります。保存してからコメントしてください",
		en: "There are unsaved changes. Save before commenting",
	})
}

func (d Dict) ReviewUnsent() string {
	return d.pick({
		ja: "  未送信",
		en: "  Unsent",
	})
}

func (d Dict) ReviewViewedNoState() string {
	return d.pick({
		ja: "viewed を保存できません。この端末に保存する場所（状態のディレクトリ）が見つかりません",
		en: "Cannot keep the viewed mark: there is no place on this computer to save it (the state directory cannot be found)",
	})
}

func (d Dict) ReviewViewedOff(path string) string {
	return d.pick({
		ja: fmt.Sprintf("viewed を外しました: %s", path),
		en: fmt.Sprintf("Unmarked as viewed: %s", path),
	})
}

func (d Dict) ReviewViewedOn(path string) string {
	return d.pick({
		ja: fmt.Sprintf("viewed にしました: %s", path),
		en: fmt.Sprintf("Marked as viewed: %s", path),
	})
}

func (d Dict) ReviewViewedOnLocal(path string) string {
	return d.pick({
		ja: fmt.Sprintf("viewed にしました: %s（この端末に保存します。GitLab には共有されません）", path),
		en: fmt.Sprintf("Marked as viewed: %s (kept on this computer: GitLab does not share the mark)", path),
	})
}

func (d Dict) ReviewViewedOnLocalForgejo(path string) string {
	return d.pick({
		ja: fmt.Sprintf("viewed にしました: %s（この端末に保存します。Forgejo の API には viewed がありません）", path),
		en: fmt.Sprintf("Marked as viewed: %s (kept on this computer: the API of Forgejo does not have the mark)", path),
	})
}

func (d Dict) ReviewYou() string {
	return d.pick({
		ja: "あなた",
		en: "You",
	})
}
