# shijimi

shijimi はターミナルで動く統合開発環境（TUI）です。コマンド名は `shj` です。

- 画面の作りは **VS Code** に合わせています。
- 編集操作は Helix 風のモード編集です。

## できること

| 機能 | 説明 | ページ |
| --- | --- | --- |
| モード編集 | Helix 風のノーマル / 挿入 / 選択モード。マルチカーソル | [編集（Helix モード）](editing-helix.ja.md) |
| ファイルツリー | Git の変更状態を M / U / A で表示 | [ファイルと検索](files.ja.md) |
| 検索と置換 | プロジェクト全体の検索と置換（フローティング窓） | [ファイルと検索](files.ja.md) |
| LSP | 診断・補完・ホバー・シグネチャヘルプ・定義へ移動・参照・名前の変更・コードアクション・シンボル一覧・整形 | [LSP](lsp.ja.md) |
| 差分モード | ファイル全体を diff で見ながら編集する。比較元は `HEAD` とプルリクエストの base | [差分モード](review.ja.md) |
| プレビュー | Markdown（mermaid を含む）と画像 | [プレビュー](preview.ja.md) |
| ターミナル | 画面下のターミナルパネル | [ターミナル](terminal.ja.md) |
| ブラウザ | URL を開く場所 | [外部ブラウザ](browser.ja.md) |
| エージェント連携 | Claude Code の IDE 連携。選択範囲を AI エージェントへ渡す | [AI エージェント連携](agent.ja.md) |

## 最初に読むページ

1. [インストールと起動](install.ja.md)
2. [画面の見方](screen.ja.md)
3. [編集（Helix モード）](editing-helix.ja.md)
