# インストールと起動

## インストール

次のどれか 1 つを実行します。

```sh
nix run github:mm1995tk/kisui-terminal/shj-release#shijimi-editor   # インストールせずにその場で起動
nix profile install github:mm1995tk/kisui-terminal/shj-release#shijimi-editor
go install github.com/mm1995tk/kisui-terminal/cmd/shj@shj-release      # shj コマンドとして入れる
go install github.com/mm1995tk/kisui-terminal/cmd/shijimi@shj-release  # 同じものを shijimi コマンドとして入れる
npm install -g shijimi-editor                                          # shj と shijimi の両方を入れる（Linux と、Apple シリコンの macOS）
```

どれも最新のリリースを入れます。Nix のコマンドと `go install` は `shj-release` ブランチを、npm はリリースのときに publish したバイナリを取ります。`main` のリリース前の変更は入りません。

`main` のリリース前の変更を試すには、nightly 版を入れます。`shj` と並べて `shj-nightly`（と `shijimi-nightly`）として入り、設定は `~/.config/shijimi-editor-nightly/` を読み（[設定ファイル](config.md#nightly-版)）、ソケットのディレクトリも別で、設定の `[experimental]`（試している途中の機能）が既定で有効です。Nix は入れる時点の最新の `main` からビルドします。npm は毎日 publish したビルドを取ります。

```sh
nix run github:mm1995tk/kisui-terminal#shijimi-editor-nightly
nix profile install github:mm1995tk/kisui-terminal#shijimi-editor-nightly
npm install -g shijimi-editor-nightly   # Linux と、Apple シリコンの macOS
```

home-manager で入れる方法は [Nix と home-manager](nix.md) にあります。

## 必要なもの

shijimi 本体だけで編集はできます。次の機能は、別のコマンドが必要です。

| 機能 | 必要なコマンド |
| --- | --- |
| 差分モードでプルリクエストの base と比べる | GitHub: [gh](https://cli.github.com/)。`gh auth login` を済ませておく。GitLab: [glab](https://gitlab.com/gitlab-org/cli) 1.139.0 以降。`glab auth login` を済ませておく。Forgejo と Gitea: [tea](https://gitea.com/gitea/tea) 0.13 以降。`tea login add` を済ませておく |
| ファイルツリーの Git の状態、差分モード | `git` |
| LSP | 各言語のサーバー（`gopls`、`rust-analyzer` など） |
| mermaid の図 | [mermaid-cli](https://github.com/mermaid-js/mermaid-cli)（`mmdc`） |
| 設定を Nix で書く | `nix` |
| システムのクリップボードへのコピーと貼り付け（`Space y` / `Space p`） | Wayland は `wl-copy` と `wl-paste`、X11 は `xclip` か `xsel`、macOS は `pbcopy` と `pbpaste`（macOS には最初から入っている）。無いときは shijimi の中のクリップボードだけを使う |
| PR を外部ブラウザで開く（`Space v o`） | Linux は `xdg-open`、macOS は `open`（macOS には最初から入っている） |
| ファイルツリーのアイコン | Nerd Font を設定したターミナル |

## 起動

```sh
shj            # カレントディレクトリを開く
shj ./src      # ディレクトリを開く
shj main.go    # ファイルだけを編集する（単体編集モード）
shj --preview notes.md   # Markdown のファイルをプレビュー付きで開く
shj --tui      # kisui-terminal の中でも、ターミナルの中で動かす
```

`shj` の代わりに `shijimi` と打っても同じです（Nix で入れたときは両方入ります）。

ファイルを渡すと、そのファイルだけを編集する単体編集モードで開きます。`$EDITOR` から呼ぶ使い方を想定しています。ファイルツリー・LSP・ターミナル・差分モード・Claude Code の IDE 連携は起動せず、タブも使いません。`Ctrl+Q` か `Space q q` でファイルを閉じると shijimi を終了するので、呼び出し元は終了を待って次へ進めます。存在しないパスは空のバッファで開き、保存したときにファイルを作ります。ディレクトリを渡したときの動作は変わりません。

`--preview`（`shj --preview notes.md`）を付けると、開いた直後に Markdown のプレビューが横に出ます（`Space m` を 1 回押したときと同じです）。Markdown 以外のファイルは普通に開きます。`--preview` に渡せるのはファイルで、ディレクトリは渡せません。`-` で始まる名前のファイルは `--` の後ろに書きます（`shj -- -x.md`）。知らないオプションは、ファイル名にせずエラーにします。

kisui-terminal のペインで `shj` と打つと、そのペインにエディタが開きます。ターミナルの代わりに kisui-terminal の Window がエディタを描き、閉じるとターミナルに戻ります。`shj` は閉じるまで待つので、`$EDITOR` としても使えます（`EDITOR=shj git commit`）。環境変数とフォルダは、そのターミナルのものです。`shj --tui` と打つと、ほかの端末と同じように、ターミナルの中で動きます。ペインの中の tmux・screen・zellij・herdr でも、ターミナルの中で動きます。

## 終了

`Ctrl+Q` を押します。未保存のファイルがあると、先にステータス行で確かめます。`y` で破棄して終了し、`n` か `Esc` で編集を続けます。もう一度 `Ctrl+Q` を押しても、答えにはなりません。`Space q q` でも終了できます（未保存のファイルがあるときは終了しません）。

!!! note "サブコマンドと同じ名前のファイル"
    第 1 引数が `diff` / `skill` のときは、サブコマンドとして扱います。
    同じ名前のファイルを開くときは `./diff` のように書きます。
    サブコマンドは [AI エージェント連携](agent.md) で説明します。
