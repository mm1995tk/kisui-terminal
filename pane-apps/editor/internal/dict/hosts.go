package dict

// This file has the strings about the hosts of pull requests: GitHub (gh), GitLab (gl), and
// Forgejo and Gitea (fj).

import "fmt"

func (d Dict) GitHubDiverged() string {
	return d.pick({
		ja: "ローカルと PR が分岐しています",
		en: "The local branch and the PR have diverged",
	})
}

func (d Dict) GitHubPendingDraft(url string) string {
	return d.pick({
		ja: fmt.Sprintf("GitHub に送信していない下書きのレビューがあります。%s で送信するか破棄してから、もう一度送ってください", url),
		en: fmt.Sprintf("There is a draft review not yet sent to GitHub. Submit it with %s or discard it, then try again", url),
	})
}

func (d Dict) GitHubPRUpdated() string {
	return d.pick({
		ja: "PR が更新されました。r で pull します",
		en: "The PR was updated. Press r to pull",
	})
}

func (d Dict) GitHubUnpushed(n int) string {
	return d.pick({
		ja: fmt.Sprintf("push していないコミットが %d 個あります", n),
		en: fmt.Sprintf("There are %d unpushed commits", n),
	})
}

func (d Dict) GitLabBadPR() string {
	return d.pick({
		ja: "glab から受け取ったマージリクエストの target のブランチか head のコミットが使えない形です",
		en: "The merge request from glab has a target branch or head commit that cannot be used",
	})
}

func (d Dict) GitLabMoved() string {
	return d.pick({
		ja: "読み込んだ後に GitLab のマージリクエストが変わりました。r で読み直してから、もう一度送ってください",
		en: "The merge request changed on GitLab after it was read. Press r to reload it, then send again",
	})
}

func (d Dict) GitLabNoMR() string {
	return d.pick({
		ja: "今のブランチには開いているマージリクエストがありません",
		en: "The current branch has no open merge request",
	})
}

func (d Dict) GitLabNoProject() string {
	return d.pick({
		ja: "リモート origin の URL から GitLab のプロジェクトを読めません",
		en: "The project on GitLab cannot be read from the URL of the remote origin",
	})
}

func (d Dict) GitLabNoRequest(version string) string {
	return d.pick({
		ja: fmt.Sprintf("この GitLab（%s）は API から変更の要求を受け付けません（GitLab 19.2 以降が必要です）。コメントとして送ってください", version),
		en: fmt.Sprintf("This GitLab (%s) cannot take a request for changes through its API: that needs GitLab 19.2 or later. Send the review as a comment instead", version),
	})
}

func (d Dict) GitLabNotRequested(url string) string {
	return d.pick({
		ja: fmt.Sprintf("コメントは送りましたが、GitLab ではあなたのレビューが「変更を要求」になっていません（このマージリクエストのレビュアーでないか、変更を要求できない場合があります）。%s で確かめてください", url),
		en: fmt.Sprintf("Sent the comments, but GitLab does not show your review as a request for changes (you may not be a reviewer of the merge request, or not allowed to request changes on it). Look at %s", url),
	})
}

func (d Dict) GitLabNotInDiff() string {
	return d.pick({
		ja: "このファイルはマージリクエストの差分にありません",
		en: "the file is not in the diff of the merge request",
	})
}

func (d Dict) GitLabPendingDraft(url string) string {
	return d.pick({
		ja: fmt.Sprintf("GitLab に公開していない下書きのコメントがあります。%s で公開するか破棄してから、もう一度送ってください", url),
		en: fmt.Sprintf("You have draft comments not yet published on GitLab. Publish or discard them at %s, then try again", url),
	})
}

func (d Dict) ForgejoBadPR() string {
	return d.pick({
		ja: "tea から受け取ったプルリクエストの base のブランチか head のコミットが使えない形です",
		en: "The pull request from tea has a base branch or head commit that cannot be used",
	})
}

func (d Dict) ForgejoBranchTaken(branch string) string {
	return d.pick({
		ja: fmt.Sprintf("このプルリクエストのものではないブランチ %s が、すでに手元にあります（プルリクエストはフォークからのものです）。そのブランチの名前を変えるか消してから、もう一度試してください", branch),
		en: fmt.Sprintf("There is already a local branch %s that is not this pull request's (the pull request comes from a fork). Rename or delete that branch, then try again", branch),
	})
}

func (d Dict) ForgejoMoved() string {
	return d.pick({
		ja: "読み込んだ後にサーバーのプルリクエストが変わりました。r で読み直してから、もう一度送ってください",
		en: "The pull request changed on the server after it was read. Press r to reload it, then send again",
	})
}

func (d Dict) ForgejoNoBranch() string {
	return d.pick({
		ja: "このプルリクエストのブランチはもう無いので、checkout できません",
		en: "The branch of this pull request is gone, so it cannot be checked out",
	})
}

func (d Dict) ForgejoNoFile() string {
	return d.pick({
		ja: "Forgejo にはファイル全体へのコメントがありません。Space v c で行にコメントしてください",
		en: "Forgejo has no comments on a whole file. Comment on a line with Space v c",
	})
}

func (d Dict) ForgejoNoFilePending(path string) string {
	return d.pick({
		ja: fmt.Sprintf("Forgejo にはファイル全体へのコメントがありません。%s の未送信コメントを消してから、もう一度送ってください", path),
		en: fmt.Sprintf("Forgejo has no comments on a whole file: delete the unsent comment on %s, then send again", path),
	})
}

func (d Dict) ForgejoNoLogin() string {
	return d.pick({
		ja: "tea に、このリポジトリのサーバーのログインがありません。tea login add で足してから、もう一度試してください",
		en: "tea has no login for the server of this repository. Add one with tea login add, then try again",
	})
}

func (d Dict) ForgejoNoPR() string {
	return d.pick({
		ja: "今のブランチには開いているプルリクエストがありません",
		en: "The current branch has no open pull request",
	})
}

func (d Dict) ForgejoNoRange() string {
	return d.pick({
		ja: "Forgejo では、コメントは 1 行にだけ付けられます。行を選ばずにコメントしてください",
		en: "On Forgejo a comment goes on one line only. Comment without selecting lines",
	})
}

func (d Dict) ForgejoNoRangePending(path string, first, last int) string {
	return d.pick({
		ja: fmt.Sprintf("Forgejo では、コメントは 1 行にだけ付けられます。%s の %d〜%d 行の未送信コメントを消してから、もう一度送ってください", path, first, last),
		en: fmt.Sprintf("On Forgejo a comment goes on one line only: delete the unsent comment on %s lines %d-%d, then send again", path, first, last),
	})
}

func (d Dict) ForgejoNoReply(url string) string {
	return d.pick({
		ja: fmt.Sprintf("このサーバーの API では返信できません（Forgejo 7.0 以降か Gitea 1.27 以降が必要です）。%s で返信してください", url),
		en: fmt.Sprintf("The API of this server cannot add a reply (that needs Forgejo 7.0 or later, or Gitea 1.27 or later). Reply at %s", url),
	})
}

func (d Dict) ForgejoNoResolve(url string) string {
	return d.pick({
		ja: fmt.Sprintf("このサーバーの API ではコメントを解決にできません（Forgejo にはその API が無く、Gitea は 1.26 以降にあります）。%s で操作してください", url),
		en: fmt.Sprintf("The API of this server cannot resolve a comment (Forgejo has no such request; Gitea has it from 1.26). Do it at %s", url),
	})
}

func (d Dict) ForgejoOldTea() string {
	return d.pick({
		ja: "tea がリクエストの結果を伝えませんでした。shijimi-editor には tea 0.13 以降が必要です",
		en: "tea did not report the status of the request. shijimi-editor needs tea 0.13 or later",
	})
}

func (d Dict) ForgejoPendingDraft(url string) string {
	return d.pick({
		ja: fmt.Sprintf("サーバーに、まだ送っていない自分のレビュー（pending）があります。%s で送るか破棄してから、もう一度送ってください", url),
		en: fmt.Sprintf("You have a review not yet sent on the server (pending). Send or discard it at %s, then try again", url),
	})
}

func (d Dict) ForgejoSentAs(state, url string) string {
	return d.pick({
		ja: fmt.Sprintf("レビューは送りましたが、サーバーでは %s になっています。%s で確かめてください", state, url),
		en: fmt.Sprintf("Sent the review, but the server shows it as %s. Look at %s", state, url),
	})
}

func (d Dict) GitHubNotFetchedNoHead() string {
	return d.pick({
		ja: "PR と比べられません（このフォルダを信頼していないので、PR を取ってきていません。Space o f で信頼すると比べます）",
		en: "Cannot compare with the PR: the folder is not trusted, so the PR was not fetched. Space o f to trust it and compare",
	})
}

func (d Dict) GitHubNotFetchedStale() string {
	return d.pick({
		ja: "PR を取ってきていないので、手元の古い base と比べています。PR に無い変更が並ぶことがあります（Space o f で信頼すると取ってきて比べます）",
		en: "The PR was not fetched, so this compares with the local base, which may be old. Changes not in the PR may be listed (Space o f to trust the folder, fetch and compare)",
	})
}
