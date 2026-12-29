package dict

// hosts is the strings about the hosts of pull requests: GitHub (gh), GitLab (gl), and
// Forgejo and Gitea (fj).
var hosts = table{
	"gh.diverged": {
		ja: "ローカルと PR が分岐しています",
		en: "The local branch and the PR have diverged",
	},
	"gh.pendingdraft": {
		ja: "GitHub に送信していない下書きのレビューがあります。%s で送信するか破棄してから、もう一度送ってください",
		en: "There is a draft review not yet sent to GitHub. Submit it with %s or discard it, then try again",
	},
	"gh.prupdated": {
		ja: "PR が更新されました。r で pull します",
		en: "The PR was updated. Press r to pull",
	},
	"gh.unpushed": {
		ja: "push していないコミットが %d 個あります",
		en: "There are %d unpushed commits",
	},
	"gl.badpr": {
		ja: "glab から受け取ったマージリクエストの target のブランチか head のコミットが使えない形です",
		en: "The merge request from glab has a target branch or head commit that cannot be used",
	},
	"gl.moved": {
		ja: "読み込んだ後に GitLab のマージリクエストが変わりました。r で読み直してから、もう一度送ってください",
		en: "The merge request changed on GitLab after it was read. Press r to reload it, then send again",
	},
	"gl.nomr": {
		ja: "今のブランチには開いているマージリクエストがありません",
		en: "The current branch has no open merge request",
	},
	"gl.noproject": {
		ja: "リモート origin の URL から GitLab のプロジェクトを読めません",
		en: "The project on GitLab cannot be read from the URL of the remote origin",
	},
	"gl.norequest": {
		ja: "この GitLab（%s）は API から変更の要求を受け付けません（GitLab 19.2 以降が必要です）。コメントとして送ってください",
		en: "This GitLab (%s) cannot take a request for changes through its API: that needs GitLab 19.2 or later. Send the review as a comment instead",
	},
	"gl.notrequested": {
		ja: "コメントは送りましたが、GitLab ではあなたのレビューが「変更を要求」になっていません（このマージリクエストのレビュアーでないか、変更を要求できない場合があります）。%s で確かめてください",
		en: "Sent the comments, but GitLab does not show your review as a request for changes (you may not be a reviewer of the merge request, or not allowed to request changes on it). Look at %s",
	},
	"gl.notindiff": {
		ja: "このファイルはマージリクエストの差分にありません",
		en: "the file is not in the diff of the merge request",
	},
	"gl.pendingdraft": {
		ja: "GitLab に公開していない下書きのコメントがあります。%s で公開するか破棄してから、もう一度送ってください",
		en: "You have draft comments not yet published on GitLab. Publish or discard them at %s, then try again",
	},
	"fj.badpr": {
		ja: "tea から受け取ったプルリクエストの base のブランチか head のコミットが使えない形です",
		en: "The pull request from tea has a base branch or head commit that cannot be used",
	},
	"fj.branchtaken": {
		ja: "このプルリクエストのものではないブランチ %s が、すでに手元にあります（プルリクエストはフォークからのものです）。そのブランチの名前を変えるか消してから、もう一度試してください",
		en: "There is already a local branch %s that is not this pull request's (the pull request comes from a fork). Rename or delete that branch, then try again",
	},
	"fj.moved": {
		ja: "読み込んだ後にサーバーのプルリクエストが変わりました。r で読み直してから、もう一度送ってください",
		en: "The pull request changed on the server after it was read. Press r to reload it, then send again",
	},
	"fj.nobranch": {
		ja: "このプルリクエストのブランチはもう無いので、checkout できません",
		en: "The branch of this pull request is gone, so it cannot be checked out",
	},
	"fj.nofile": {
		ja: "Forgejo にはファイル全体へのコメントがありません。Space v c で行にコメントしてください",
		en: "Forgejo has no comments on a whole file. Comment on a line with Space v c",
	},
	"fj.nofile.pending": {
		ja: "Forgejo にはファイル全体へのコメントがありません。%s の未送信コメントを消してから、もう一度送ってください",
		en: "Forgejo has no comments on a whole file: delete the unsent comment on %s, then send again",
	},
	"fj.nologin": {
		ja: "tea に、このリポジトリのサーバーのログインがありません。tea login add で足してから、もう一度試してください",
		en: "tea has no login for the server of this repository. Add one with tea login add, then try again",
	},
	"fj.nopr": {
		ja: "今のブランチには開いているプルリクエストがありません",
		en: "The current branch has no open pull request",
	},
	"fj.norange": {
		ja: "Forgejo では、コメントは 1 行にだけ付けられます。行を選ばずにコメントしてください",
		en: "On Forgejo a comment goes on one line only. Comment without selecting lines",
	},
	"fj.norange.pending": {
		ja: "Forgejo では、コメントは 1 行にだけ付けられます。%s の %d〜%d 行の未送信コメントを消してから、もう一度送ってください",
		en: "On Forgejo a comment goes on one line only: delete the unsent comment on %s lines %d-%d, then send again",
	},
	"fj.noreply": {
		ja: "このサーバーの API では返信できません（Forgejo 7.0 以降か Gitea 1.27 以降が必要です）。%s で返信してください",
		en: "The API of this server cannot add a reply (that needs Forgejo 7.0 or later, or Gitea 1.27 or later). Reply at %s",
	},
	"fj.noresolve": {
		ja: "このサーバーの API ではコメントを解決にできません（Forgejo にはその API が無く、Gitea は 1.26 以降にあります）。%s で操作してください",
		en: "The API of this server cannot resolve a comment (Forgejo has no such request; Gitea has it from 1.26). Do it at %s",
	},
	"fj.oldtea": {
		ja: "tea がリクエストの結果を伝えませんでした。shijimi-editor には tea 0.13 以降が必要です",
		en: "tea did not report the status of the request. shijimi-editor needs tea 0.13 or later",
	},
	"fj.pendingdraft": {
		ja: "サーバーに、まだ送っていない自分のレビュー（pending）があります。%s で送るか破棄してから、もう一度送ってください",
		en: "You have a review not yet sent on the server (pending). Send or discard it at %s, then try again",
	},
	"fj.sentas": {
		ja: "レビューは送りましたが、サーバーでは %s になっています。%s で確かめてください",
		en: "Sent the review, but the server shows it as %s. Look at %s",
	},
	"gh.notfetched.nohead": {
		ja: "PR と比べられません（このフォルダを信頼していないので、PR を取ってきていません。Space o f で信頼すると比べます）",
		en: "Cannot compare with the PR: the folder is not trusted, so the PR was not fetched. Space o f to trust it and compare",
	},
	"gh.notfetched.stale": {
		ja: "PR を取ってきていないので、手元の古い base と比べています。PR に無い変更が並ぶことがあります（Space o f で信頼すると取ってきて比べます）",
		en: "The PR was not fetched, so this compares with the local base, which may be old. Changes not in the PR may be listed (Space o f to trust the folder, fetch and compare)",
	},
}
