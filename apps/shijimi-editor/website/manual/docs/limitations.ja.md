# 制限

現在わかっている制限です。

- 画像と mermaid の図は Kitty graphics protocol に対応した端末（Kitty / Ghostty / WezTerm など）でしか表示できません。
- Web ページを表示するブラウザは入っていません。外部ブラウザで開いてください（[外部ブラウザ](browser.md)）。
- 差分モードでは、まだプルリクエストにコメントやレビューを送れません。
- プルリクエストの base と比べるには `gh` と `gh auth login` が必要です（GitLab のマージリクエストでは `glab` と `glab auth login`）。
- プルリクエストを扱えるのは GitHub と GitLab です。GitLab では viewed をこの端末に保存し、変更の要求には GitLab 19.2 以降が必要です（[差分モード](review.md#gitlab-のマージリクエスト)）。
