# 制限

現在わかっている制限です。

- 画像と mermaid の図は Kitty graphics protocol に対応した端末（Kitty / Ghostty / WezTerm など）でしか表示できません。
- Web ページを表示するブラウザは入っていません。外部ブラウザで開いてください（[外部ブラウザ](browser.ja.md)）。
- 差分モードでは、まだプルリクエストにコメントやレビューを送れません。
- プルリクエストの base と比べるには `gh` と `gh auth login` が必要です（GitLab のマージリクエストでは `glab` 1.139.0 以降と `glab auth login`、Forgejo と Gitea のプルリクエストでは `tea` 0.13 以降と `tea login add`）。
- プルリクエストを扱えるのは GitHub・GitLab・Forgejo・Gitea です。GitLab では viewed をこの端末に保存し、変更の要求には GitLab 19.2 以降が必要です（[差分モード](review.ja.md#gitlab-のマージリクエスト)）。
- Forgejo と Gitea では、viewed をこの端末に保存し、コメントは 1 行にだけ付けられます（行の範囲とファイル全体には付けられません）。スレッドの解決は、Forgejo ではできません（Gitea では 1.26 以降が必要です）（[差分モード](review.ja.md#forgejo-と-gitea-のプルリクエスト)）。
