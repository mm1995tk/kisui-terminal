# <img src="website/manual/docs/assets/icon.png" alt="" width="32" align="top"> shijimi

[English](README.md) | 日本語

ターミナルで動く統合開発環境 (TUI) です。画面の作りは VS Code に合わせています。編集操作は Helix 風のモード編集です。コマンド名は `shj` です。

ホームページ: <https://mm1995tk.github.io/kisui-terminal/shijimi-editor/ja/> / 説明書（英語と日本語）: <https://mm1995tk.github.io/kisui-terminal/shijimi-editor/manual/ja/>（ソースは [`website/home/`](website/home/) と [`website/manual/`](website/manual/)）

## 機能

- **モード編集**：Helix 風のモード編集（ノーマル / 挿入 / 選択、`:` コマンド）
- **マルチカーソル**（Helix 風）：`C` / `Alt+C` で下 / 上の行に複製、`s` で選択範囲を正規表現で分割、`,` で 1 つに戻す。挿入・削除・`c` などは全カーソルに適用
- **ファイルツリー**（Git の変更状態を M / U / A で表示）
- **LSP**：診断・補完・ホバー・シグネチャヘルプ・定義へ移動・参照・名前の変更・コードアクション・シンボル一覧・整形
- **LSP の設定**は Helix と互換がある `languages.toml` で書きます（`.shijimi-editor/languages.toml` か `~/.config/shijimi-editor/languages.toml`）。Helix から移る人は、`languages.toml` を `~/.config/shijimi-editor/` にコピーしてください
- **差分モード**（`Space g h` で作業ツリーを `HEAD` と、`Space g p` でプルリクエストの base と比べる。`Space g x` で、PR の base ← 作業ツリー・PR の base ← `HEAD`・`HEAD` ← 作業ツリーのあいだで比べるものを切り替える）：エディター全体を差分モードに切り替えます。変更ファイルをツリー（CHANGES）で出し、変更のあるファイルは**ファイル全体**を左右分割（または統合）の diff で開きます。右側が作業ツリーのときは、右側を編集できます。右端のバーで変更の位置がわかり、行の中で変わった部分を強調します（下記）
- **画像のプレビュー**（PNG / JPEG / GIF / BMP / WebP / TIFF）
- **Markdown のプレビュー**（`Space m`）：見出し・リスト・コード・表を整形し、編集中のバッファの右に並べて表示します。もう一度押すとプレビューだけを全幅で表示します。mermaid のコードブロックは図として、1 行に画像だけを書いた `![説明](パス)` は画像として表示します（下記）
- **現在の文脈をエージェントへ送る**（`Space a` / コマンドパレット）：選択範囲（なければカーソル行）を `パス:行-行`・本文・該当行の診断に整形し、プレビューで確認してからターミナルパネルへ貼り付けます（Enter は押しません）
- **Claude Code の IDE 連携**：ターミナルパネルの Claude Code から、選択範囲・開いているファイル・診断を取得し、変更を差分で承認できます（承認後に Claude Code が書き込みます。下記「エージェント連携」）
- 開いているファイルを出すタイトル行、シンタックスハイライト、Quick Open、プロジェクト全体の検索、ターミナルパネル、マウス操作

## インストール

> shijimi-editor は、前はリポジトリ mm1995tk/shijimi-editor にありました。そこから入れている場合：npm はそのままで大丈夫です。Nix は、入力を `github:mm1995tk/kisui-terminal/shj-release` に、パッケージを `shijimi-editor`（nightly 版は `shijimi-editor-nightly`）に変えてください。`go install` は下のパスを使ってください。元のほうは v0.13.0 のまま止まります。

```sh
nix run github:mm1995tk/kisui-terminal/shj-release#shijimi-editor   # その場で起動
nix profile install github:mm1995tk/kisui-terminal/shj-release#shijimi-editor
go install github.com/mm1995tk/kisui-terminal/cmd/shj@shj-release      # shj コマンドとして入れる
go install github.com/mm1995tk/kisui-terminal/cmd/shijimi@shj-release  # 同じものを shijimi コマンドとして入れる
npm install -g shijimi-editor                                          # shj と shijimi の両方を入れる（Linux と、Apple シリコンの macOS）
```

どれも最新のリリースを入れます。Nix のコマンドと `go install` は `shj-release` ブランチを、npm はリリースのときに publish したバイナリを取ります。同じバイナリを `shj-<os>-<cpu>`（`shj-linux-x64`・`shj-linux-arm64`・`shj-darwin-arm64`。Intel の macOS には対応していません）として、タグが `shj-v` で始まる各 [GitHub Release](https://github.com/mm1995tk/kisui-terminal/releases?q=shj-v) にも置いています。`main` のリリース前の変更は入りません。

`main` のリリース前の変更を試すには、nightly 版を入れます。`shj` と並べて `shj-nightly`（と `shijimi-nightly`）として入り、設定は `~/.config/shijimi-editor-nightly/` を読み（そのディレクトリが無い間は `~/.config/shijimi-editor/` を読みます）、ソケットのディレクトリも別で、設定の `[experimental]`（試している途中の機能）が既定で有効です。Nix は入れる時点の最新の `main` からビルドします。npm は毎日 publish したビルド（dist-tag `nightly`、版は `X.Y.Z-nightly.<yyyymmdd>.<sha>`）を取り、同じバイナリを `shj-nightly-<os>-<cpu>` として [`shj-nightly` の pre-release](https://github.com/mm1995tk/kisui-terminal/releases/tag/shj-nightly) にも置いています。

```sh
nix run github:mm1995tk/kisui-terminal#shijimi-editor-nightly
nix profile install github:mm1995tk/kisui-terminal#shijimi-editor-nightly
npm install -g shijimi-editor-nightly   # shj-nightly と shijimi-nightly を入れる（Linux と、Apple シリコンの macOS）
npx shijimi-editor-nightly              # 入れずにその場で起動
```

プルリクエストの base と比べるには [gh](https://cli.github.com/) と `gh auth login` が必要です。GitLab のマージリクエストでは、代わりに [glab](https://gitlab.com/gitlab-org/cli) 1.139.0 以降と `glab auth login` が必要です。`origin` が `gitlab.com` のリポジトリは GitLab として扱います。自分で建てた GitLab は、ホスト名を `~/.config/shijimi-editor/config.toml` に書きます。

```toml
[pr.hosts]
"git.example.com" = "gitlab"
```

Forgejo と Gitea のプルリクエストでは、[tea](https://gitea.com/gitea/tea) 0.13 以降と `tea login add` が必要です。`origin` が `codeberg.org` か `gitea.com` のリポジトリは Forgejo・Gitea として扱います。自分で建てたサーバーは、同じようにホスト名を `"forgejo"` か `"gitea"` で書きます。

```toml
[pr.hosts]
"code.example.com" = "forgejo"
```

それ以外のホストは GitHub として扱います。GitLab と Forgejo での違いはマニュアルにあります（[GitLab](https://mm1995tk.github.io/kisui-terminal/shijimi-editor/manual/ja/review/#gitlab-のマージリクエスト)、[Forgejo と Gitea](https://mm1995tk.github.io/kisui-terminal/shijimi-editor/manual/ja/review/#forgejo-と-gitea-のプルリクエスト)）。

### kisui-terminal

[kisui-terminal](https://github.com/mm1995tk/kisui-terminal) は、shijimi-editor と強く連携する別のアプリです。窓を欄に分け、欄にターミナル（その中で `shj`）・動画・画像・PDF・ブラウザを置きます。版もリリースも別で、組み合わせを確かめた版の `shj` を同梱しています（欄の中ではその `shj` が先に動きます。自分で入れた `shj` の版には左右されません）。入れ方は kisui-terminal の README にあります。`shj` は、そのターミナルの中でも、ほかのターミナルと同じに動きます。

## 使い方

```sh
shj            # カレントディレクトリを開く
shj ./src      # ディレクトリを開く
shj main.go    # ファイルだけを編集する（単体編集モード。$EDITOR 向け）
shj --preview notes.md   # Markdown のファイルをプレビュー付きで開く
shj --tui      # kisui-terminal の中でも、ターミナルの中で動かす
```

`shj` の代わりに `shijimi` と打っても同じです（Nix で入れたときは両方入ります）。

ファイルを渡すと単体編集モードになります。ファイルツリー・LSP・ターミナル・差分モードを起動せず、`Ctrl+Q` か `Space q q` で閉じると終了します（詳しくは[インストールと起動](website/manual/docs/install.ja.md)）。`--preview` を付けると、開いた直後に Markdown のプレビューを横に出します（Markdown 以外のファイルは普通に開きます）。`-` で始まるファイル名は `--` の後ろに書きます（`shj -- -x.md`）。知らないオプションはエラーです。

kisui-terminal のペインで `shj` と打つと、そのペインにエディタが開きます。ターミナルの代わりに kisui-terminal の Window がエディタを描き、閉じるとターミナルに戻ります。`shj` は閉じるまで待つので、`$EDITOR` としても使えます（`EDITOR=shj git commit`）。環境変数とフォルダは、そのターミナルのものです。`shj --tui` と打つと、ほかの端末と同じように、ターミナルの中で動きます。ペインの中の tmux・screen・zellij・herdr でも、ターミナルの中で動きます。

## 設定

次の順に読み込み、後のものが優先されます（`languages.toml` は Helix と同じ書き方です。Helix から移る人は、`languages.toml` を `~/.config/shijimi-editor/` にコピーして、shijimi-editor が読まない項目を消してください）。設定ファイルに間違い（書き方の間違い・型の違い）があると、shijimi-editor は起動せず、ファイルの場所・行・理由を出します。知らない項目は無視して、警告を出します。

1. 組み込みの既定値（gopls / rust-analyzer / typescript-language-server など）
2. `~/.config/shijimi-editor/languages.toml`、`languages.local.toml`、`config.toml`、`config.local.toml`
3. プロジェクトの `.shijimi-editor/languages.toml`、`languages.local.toml`、`config.toml`、`config.local.toml`

同じフォルダでは、`config.local.toml` が `config.toml` より、`languages.local.toml` が `languages.toml` より優先されます。`.local` のファイルは、自分の手元だけで変えるものを書く場所です。home-manager が書き出す `config.toml` は読み取り専用で、プロジェクトの `.shijimi-editor/config.toml` は git で共有するためです。プロジェクトでは `.shijimi-editor/*.local.toml` を `.gitignore` に入れてください。

エディタが動かすコマンド（言語サーバーの `command`・`args`・`environment`、`formatter`、`editor.mermaid-command`）と `[keys]`・`[pr]` は、自分の `~/.config/shijimi-editor/` からだけ読みます。プロジェクトの `.shijimi-editor/` に書くと間違いです。

`~/.config` は、`$XDG_CONFIG_HOME` があればその場所です。macOS も含めて、OS を問わずこの場所から読みます（`~/Library/Application Support` からは読みません）。

### 画面の言語

画面の文字（ステータス行・コマンドパレット・エラーメッセージ・`shj --help`）の言語は、既定が英語です。`config.toml` の `ui-language` で切り替えます。

```toml
ui-language = "ja"   # "en"（既定）または "ja"
```

`LANG` などの環境変数からは選びません。`en` と `ja` 以外の値は無視します。`Space o r` で再起動なしに反映します。

操作の名前は、日本語にしても英語のままです（Space メニュー・`?` の一覧・コマンドパレット・キーの案内（`Enter:open`・`Esc cancel` など）・窓の見出し）。あなたとコーディングエージェントが、同じ言葉で操作を指せるようにするためです。日本語になるのは文（ヒント・知らせ・エラー・確認・説明）だけです。

### テーマ

`config.toml` の `theme` か、実行中の `Space o t` で切り替えます。コマンドパレットの「Settings: Switch theme」からも選べます。

- 組み込み: `github-dark`（既定）、`dark-plus`、`light-plus`
- Helix の `github_dark*` は `github-dark`、`github_light*` と `light` は `light-plus` に対応付けます

```toml
theme = "github_light"
```

### LSP の設定例（`~/.config/shijimi-editor/languages.toml`）

```toml
[language-server.my-gopls]
command = "gopls"
args = ["serve"]
config = { gofumpt = true }          # initializationOptions として送ります
environment = { GOFLAGS = "-tags=integration" }

[[language]]
name = "go"
language-servers = ["my-gopls"]
roots = ["go.mod"]
indent = { tab-width = 4, unit = "\t" }
```

対応しているキー：`[language-server.*]` の `command` `args` `config` `environment`、`[[language]]` の `name` `language-id` `file-types` `roots` `language-servers` `indent.unit`。

### TypeScript 7（tsgo）

TypeScript・JavaScript（TSX・JSX を含む）は、Go 版の TypeScript 7 が入っていれば、設定なしでそれを使います。組み込みのサーバー `tsgo` が、次のうち最初に見つかったものを `--lsp --stdio` で起動します。

1. PATH にある `tsgo`
2. PATH にある `tsc` のうち、`tsc --version` が 7 以上のもの（Nix は TypeScript 7 を `tsc` という名前で入れます）。旧版の `tsc` は言語サーバーとして起動しません。

どちらも無ければ、従来どおり `typescript-language-server --stdio` を使います。`tsc --version` は、TypeScript・JavaScript のファイルを初めて開いたときに 1 回だけ実行し、入力を止めません。

- 効く設定は `[language-server.tsgo]` のもの（`args`・`environment`・`config`）です。自分の設定フォルダでそこに `command` を書くと、そのコマンドをそのまま使います。
- `typescript-language-server` のままにするには、その言語に `language-servers = ["typescript-language-server"]` と書きます。`[language-server.typescript-language-server]` に何か書いた場合（自分の設定フォルダでも、プロジェクトの `.shijimi-editor/` でも）も、その `config` が効かなくならないように、従来サーバーのままにします。
- Go 版を明示するには `language-servers = ["tsgo"]` と書きます。版が 7 以上の `tsc` も使います。
- Go 版を入れた後や、これらの設定を変えた後は、`Space l R` で開いているファイルにも効きます（`Space o r` では、その後に開いたファイルにだけ効きます）。

### エディタの設定（`config.toml`）

```toml
[editor]
line-number = "relative"  # 行番号の表示
file-icons = true         # ファイルツリーとタイトルの行のコピーの Nerd Font アイコン。false で ▸/▾ と copy の文字
mermaid-command = "mmdc -q -i {in} -o {out} -b transparent -s 2"  # mermaid を PNG にする外部コマンド。空で無効
watch-files = true        # 他のプロセス（AI エージェントなど）によるファイル変更を検知して反映。未保存の編集があるファイルは :reload を待つ
mouse-hover = true        # エディタ上の単語にマウスを 0.5 秒乗せると LSP のホバーを表示。false で無効（動きだけのマウスイベントも受け取らなくなる）

# インデントガイド（インデントごとの薄い縦線）。false で無効
[editor.indent-guides]
render = true

# 自動保存（既定で有効。編集が 1 秒止まると保存。名前のないファイルは対象外）
[editor.auto-save.after-delay]
enable = true
timeout = 1000            # ミリ秒
```

### home-manager

kisui-terminal の flake（リポジトリに shijimi-editor も入っています）の `homeManagerModules.shijimi-editor` を読み込みます。`settings` が `config.toml`、`languages` が `languages.toml` として `~/.config/shijimi-editor/` に書き出されます。

```nix
{
  # inputs.kisui-terminal.url = "github:mm1995tk/kisui-terminal/shj-release";
  imports = [ inputs.kisui-terminal.homeManagerModules.shijimi-editor ];
  programs.shijimi-editor = {
    enable = true;
    settings = { editor.line-number = "relative"; };
    languages = {
      language-server.gopls.command = "gopls";
      language = [ { name = "go"; language-servers = [ "gopls" ]; } ];
    };
  };
}
```

herdr を使う場合は、`programs.shijimi-editor.herdr.enable = true` にすると、`programs.shijimi-editor.herdr.keysCommand` が herdr の `[[keys.command]]` 用のリストになります。`herdr.hideKey`（既定 `prefix+t`）のキーで `shj exec ':sh hide'`（ペインを隠す）を実行します。shijimi-editor は herdr の `config.toml` を書きません。このリストを自分の herdr の設定に差し込んでください。`herdr.enable` が `false` の間は空のリストです。

```nix
programs.shijimi-editor.herdr.enable = true;
xdg.configFile."herdr/config.toml".source = toml.generate "herdr-config.toml" {
  # ...自分の herdr の設定...
  keys.command = config.programs.shijimi-editor.herdr.keysCommand;
};
```

### Markdown プレビューと mermaid

`.md` ファイルで `Space m`（またはコマンドパレット）を押すと、バッファの右にプレビューが開きます。編集に追従し、カーソル位置に合わせてスクロールします。もう一度押すとプレビューだけを全幅で表示し、3 回目で閉じます。全幅のときは `j` / `k` やマウスホイールでスクロールします。

mermaid の図は [mermaid-cli](https://github.com/mermaid-js/mermaid-cli)（`mmdc`）で PNG にして表示します。`mmdc` が PATH に無い場合、または描画に失敗した場合は、図の代わりにソースとエラーを表示します。`mermaid-command` で別のコマンドに差し替えられます（`{in}` が入力、`{out}` が出力 PNG）。描画結果は `~/.cache/shijimi/mermaid` に保存します。

1 行に画像だけを書いた `![説明](パス)` も、同じように画像として表示します。パスは Markdown ファイルからの相対パスです。文の途中の画像と、`https://` などのファイルでない画像は文字で表示します。

## キー操作（Helix モード）

### ノーマルモード

| キー | 動作 |
| --- | --- |
| `h j k l` | 移動（数字を前に付けると回数指定） |
| `w` `b` `e` | 単語を選択しながら移動 |
| `x` | 行を選択（続けて押すと広がる） |
| `%` / `;` | すべて選択 / 選択解除 |
| `v` | 選択モード |
| `d` `c` `y` | 削除 / 変更 / ヤンク |
| `p` `P` | 後ろ / 前に貼り付け |
| `i` `a` `I` `A` `o` `O` | 挿入モードへ |
| `u` `U` | 元に戻す / やり直し |
| `f` `t` `F` `T` + 文字 | 行内で文字を探す |
| `r` + 文字 | 置き換え |
| `>` `<` | インデント |
| `J` | 行を連結 |
| `mm` | 対応する括弧へ |
| `gg` `ge` `gh` `gl` `gs` / `数字g` | ジャンプ |
| `gd` `gr` | 定義へ移動 / 参照 |
| `Ctrl+O` `Ctrl+I` | 飛ぶ前の場所へ戻る / 進む |
| `Ctrl+Alt+D` `Ctrl+Alt+U` | カーソルを元の行に残したまま画面だけを下 / 上へスクロール（動き方は `Ctrl+D` / `Ctrl+U` と同じ。キーを離したことを伝える端末では押している間 1 行ずつ、それ以外は 1 回で半画面）。画面の端に来たらカーソルは端に留まり、押し出される |
| `]d` `[d` | 次 / 前の診断 |
| `]m` `[m` | 次 / 前のエージェントの印（`shj mark`）。ファイルをまたいで進む |
| `ga` | 直前に開いていたファイルと今のファイルを行き来 |
| `/` `?` `n` `N` `*` | ファイル内の検索（Insert モードでは `Ctrl+F`）。開いた箱の中のキーは `Space /` の窓と同じで、`↑` `↓` で一致を渡り歩き、`Alt+C` `Alt+W` `Alt+R` で条件を切り替え、`Enter` で決め、`Esc` で元の場所へ戻る。一致したところ全部に色が付き、何番目の一致かが出る。決めた後の色は `Esc` で消える |
| `K` | ホバー。診断・シグネチャ・説明のセクションに分かれる。表示中は `Tab` で次のセクション、`y`（または見出しのコピーのアイコン）で今のセクションをコピー、`Ctrl+D` / `Ctrl+U`（`PgDn` / `PgUp`・ホイール）でスクロール、`z` で大きく表示 |
| `Ctrl+C` | 行コメントの切替 |

### Space メニュー

`Space` を押すと、続けて押せるキーの一覧（今使えるものだけ）がエディタ領域の右下にポップアップで出ます。`Esc` か割り当てのないキーで閉じます。グループのキー（`b` `l` `k` `g` `v` `w` `o` `q`）を押すと、その中のキーの一覧が出ます。たとえば `Space b s` で保存します。

| キー | 動作 |
| --- | --- |
| `Space f` | ファイルを開く（`main.go:120` のように行も指定できる） |
| `Space b` | バッファとファイル: `b` 開いているバッファ（最近見た順）、`s` 保存、`S` すべて保存、`n` 新しいファイル、`d` 閉じる、`o` ほかを閉じる、`D` すべて閉じる、`r` ディスクから読み直す、`y` / `Y` 相対パス / 絶対パスをコピー |
| `Space /` | プロジェクト全体を検索・置換（フローティング窓。「全文検索」の節を参照） |
| `Space e` | ファイルツリーへ移動 |
| `Space t` | ターミナルの表示切替 |
| `Space m` | Markdown プレビューの切替（並べて表示 → 全幅 → 閉じる） |
| `Space a` | 現在の文脈をエージェントへ送る |
| `Space y` `Space p` `Space P` | システムのクリップボードへコピー / 貼り付け（後ろ / 前） |
| `Space r` | ヤンクの履歴から選んで貼り付ける（`Enter` 後ろ、`Shift+Enter` 前、`Ctrl+Y` クリップボードへコピー） |
| `Space l` | LSP: `r` 名前の変更、`.` コードアクション（診断のヒントを適用する）、`s` / `S` シンボル一覧（ファイル内 / プロジェクト全体）、`d` 診断の一覧、`f` 整形、`p` 引数の案内、`R` 言語サーバーを再起動 |
| `Space k` | エージェントの印（`shj mark`）: `n` / `p` 次 / 前の印（`]m` / `[m` と同じ）、`d` カーソルの行の印を消す（見た）、`D` ファイルの印を全部消す、`l` 印の一覧 |
| `Space g` | 差分モード: `p` 比較元をプルリクエストの base にして開く / 閉じる、`h` 比較元を `HEAD` にして開く / 閉じる、`x` 比べるものを切り替える（PR の base ← 作業ツリー → PR の base ← `HEAD` → `HEAD` ← 作業ツリー）、`c` CHANGES へ移動 |
| `Space v` | レビューのメニュー（比較元がプルリクエストの base のとき） |
| `Space w` | ウィンドウ: `v` エディタを左右 2 つに分ける、`h` `l` `w` フォーカスを移す、`q` `o` 分割を閉じる、`r` リサイズモード、`b` ファイルツリーの表示切替 |
| `Space o` | 設定: `t` テーマを切り替える、`r` 設定ファイルを読み直す |
| `Space q` | 終了: `q` 終了（保存していないファイルがあれば終了しない）、`Q` 保存せずに終了、`w` すべて保存して終了、`r` 新しい版で始め直す（kisui-terminal のペインの中だけ） |
| `Space ?` | コマンドパレット |

### 挿入モード

`Esc` でノーマルモードへ戻ります。補完は `.` などの入力や 2 文字入力で自動的に出ます（`Ctrl+X` で手動）。`Tab` / `Enter` で確定します。スニペット補完は穴が選択された状態で入り、`Tab` / `Shift+Tab` で穴を移れます。

### `:` コマンド

エディタの中では打ちません（`:` を押しても何も開きません）。エディタの操作は Space メニューとコマンドパレットから行います。`config.toml` の `[keys.*]` でキーに割り当てる値と、`shj exec` で使います。

`:w` `:w <パス>` `:wa` `:q` `:q!` `:wq` `:wqa` `:o <パス>` `:n <パス>` `:bc` `:bc!` `:fmt` `:reload` `:<行番号>` `:sh <コマンド>` `:grep [-x 除外glob] [-i 含めるglob] <文字列>` `:replace [-x 除外glob] [-i 含めるglob] <文字列> => <置換後>` `:pr [番号]` `:gitdiff [on|off|head|pr|pr-head|cycle|split|unified]` `:preview` `:lsp-restart` `:config-reload`

### 全体

`Space` を押さずに効く近道は、この 3 つだけです。ほかの操作は上の Space メニューにあります（`Space ?` で一覧が出ます）。操作に近道を付けたいときは、`config.toml` の `[keys.normal]` に書きます（たとえば `":write"`）。この 3 つ以外のキーはエディタへ渡ります（たとえば `Ctrl+B` は 1 画面上へ）。

| キー | 動作 |
| --- | --- |
| `Ctrl+S` | 保存 |
| `Ctrl+Q` | 終了 |
| ``Ctrl+` `` | ターミナルの表示切替（ターミナルの中でも効きます。ターミナルがキーを受けているあいだの出口です） |

### ファイルツリー

`j/k` 移動、`Enter` 開く、`h/l` 閉じる / 展開、`a` 新しいファイル、`A` 新しいフォルダー、`r` 名前の変更、`d` 削除、`y` 相対パスをコピー、`Y` 絶対パスをコピー、`R` 更新、`Esc` エディタへ。

### 差分モード

差分モードは 2 つのものを比べます。左（変更前）は `HEAD` かプルリクエストの base、右（変更後）は作業ツリーか `HEAD` です。比べられる組み合わせは次の 3 つで、どれも同じ画面です。

| 組み合わせ（左 ← 右） | 見えるもの |
| --- | --- |
| PR の base ← 作業ツリー | 手元の変更を全部 push したら PR がどうなるか（未追跡ファイルを含む） |
| PR の base ← `HEAD` | レビューする人が今見ている PR の差分（push 済みのとき） |
| `HEAD` ← 作業ツリー | まだ commit していない変更（未追跡ファイルを含む） |

PR の base は `git merge-base <PR の base> HEAD` です。開いたキーで最初の組み合わせが決まり、`Space g x`（CHANGES では `x`）で表の順に次の組み合わせへ切り替わります。開いたキーをもう一度押すと読み直し、もう一方のキーを押すとその組み合わせに切り替わります。どの組み合わせでも、`Space g q`（`:gitdiff off`）で差分モードを閉じます。

| キー | 最初の組み合わせ |
| --- | --- |
| `Space g h` | `HEAD` ← 作業ツリー |
| `Space g p` | PR の base ← 作業ツリー。今のブランチの PR を開く。違うブランチの PR は `gh pr checkout` してから開く（`gh` が必要。GitLab では `glab mr checkout` と `glab`。Forgejo と Gitea では shijimi-editor が git で checkout する） |

- 今のブランチにプルリクエストが無いときは、`HEAD` ← 作業ツリーだけです。`Space g x` はそう伝えて、切り替えません。
- コマンドの `:gitdiff head`・`:gitdiff pr`・`:gitdiff pr-head`（`[keys.*]` や `shj exec` で使う）で、組み合わせ（`HEAD` ← 作業ツリー、PR の base ← 作業ツリー、PR の base ← `HEAD`）を直接開けます。
- 画面は上から、ヘッダー（`main（PR の base）← HEAD` のような、比べている 2 つ）、サイドバーと差分、ヘルプ行（今使えるキー）、ステータス行の順です。
- サイドバーが上下 7:3 に分かれ、下の 3 に **CHANGES**（変更ファイルのツリー）が出ます。子が 1 つだけのフォルダは `internal/config` のようにまとめます。`Tab` でファイルツリーと行き来します。
- 変更のないファイルは通常のエディターで開きます。変更のあるファイルは、ファイル全体を **Split**（左に左側、右に右側）で開きます。新規ファイル（未追跡を含む）は、エディター 1 枚で開きます。行に色は付けず、右端のバーは全体が緑になり、上のファイル名の行の `+N` / `-N` は残ります。
- 右側が作業ツリーのときは、右側を通常どおり編集・保存できます。編集すると diff がすぐに更新されます。右側が `HEAD` のときは、`HEAD` の中身を出し、編集できません（ファイル名の行に `HEAD・読み取り専用` と出ます）。移動・選択・検索・コピーはできます。
- 左側（変更前）にもカーソルを移せます。`Space w h` かクリックで左側に移り、右側と同じキーとマウスで選び、コピー（`y`）できます。編集はできません。`Space w l` かクリックで右側に戻り、`Space w w` で切り替わります。左側があるのは Split のときだけで、新規ファイルにはありません
- **Unified** にも切り替えられます（`s`、コマンドパレット、ファイル名の行の右の `[split ⇄ unified]` のクリック）。
- 差分の右端のバーに、変更の位置を色で出します（緑：追加、赤：削除、青：書き換え）。今表示している範囲は明るくなり、クリックするとその位置へスクロールします。
- 行の一部だけが変わった行は、変わった部分を濃い色で強調します。
- プルリクエストの base と比べているときは、`Space v` でレビューできます（行・範囲・ファイルへのコメント、返信、解決、suggestion の適用、viewed、承認などの送信、`Space v y` / `Space v o` での PR の URL のコピーと外部ブラウザで開く操作）。コメントは、右側の中身が PR の最新コミットと同じファイルにだけ書けます。詳しくはマニュアルの「差分モード」を参照してください。

| キー（CHANGES にフォーカス中） | 動作 |
| --- | --- |
| `j/k` | 移動 |
| `Enter` / `l` | ファイルを開く |
| `s` | 分割 / 統合の切替 |
| `x` | 比べるものの切り替え |
| `r` | 一覧の更新 |
| `Tab` | ファイルツリーへ |
| `Esc` | エディタへ |

## 制限

- ターミナルパネルは PTY 上のログインシェル（`$SHELL -l`）です。`.zshrc` などが読まれ、`vim` / `top` / `lazygit` も動きます。フォーカス中はほぼ全てのキーがシェルへ渡ります（グローバルは `Ctrl+Q` / ``Ctrl+` `` のみ）。`Ctrl+J` はシェルへ渡るので、Shift+Enter を LF で送る端末でも Claude Code で改行できます。ターミナルは 1 つだけです（複数ほしいときは herdr や tmux などのマルチプレクサを使います）。シェルが終了するとパネルが閉じ、次に開いたときに新しいシェルが起動します。マウスのホイールで流れた出力をさかのぼれます。
- 画像と mermaid の図は Kitty graphics protocol で描きます。対応した端末（Kitty / Ghostty / WezTerm など）が必要です。

## 開発

ソースは、リポジトリ [mm1995tk/kisui-terminal](https://github.com/mm1995tk/kisui-terminal) の `apps/editor/` にあります。そこの Nix の devShell を使います。direnv があれば `.envrc` で自動で入ります。`go.mod`・flake・スクリプトは kisui-terminal と共有で、リポジトリの根にあるので、コマンドはどれも根で動かします。

```sh
nix develop            # または direnv allow
go test ./apps/editor/...
go build ./cmd/shj
nix flake check        # CI が回す検査を全部（kisui-terminal の分も）
scripts/tidy.sh        # go mod tidy / gomod2nix / go fix / nix fmt
```

push の前に `scripts/tidy.sh` を実行してください（devShell の外では `nix run .#tidy` で同じことができます）。CI も同じスクリプトを動かし、差分が出たら失敗します。`go.mod` を変えたときの `gomod2nix.toml` の更新も、このスクリプトがします。

画面に出る文字列は、言語ごとの表 [`internal/i18n/en.go`](internal/i18n/en.go) と [`internal/i18n/ja.go`](internal/i18n/ja.go) にまとめています。コードは `i18n.T("キー")` で取り出し、画面の文字を直接は書きません。文字列を足すときは両方の表に同じキーを足してください（そろっているかはテストで確かめます）。操作の名前のキー（[`internal/i18n/opnames.go`](internal/i18n/opnames.go) で決めます）は、`ja.go` にも `en.go` と同じ英語を書きます（テストで確かめます）。

### 全文検索・置換

`Space /`、コマンドパレットの「Search: Search / replace in the project」、コマンドの `:grep`・`:replace` はどれも同じフローティング窓（画面の上下左右 1 桁を残してほぼ全画面）を開きます。上部に条件（Search・Replace・Include・Exclude の 4 欄を枠線付きの箱で 2 列に並べ、選択中の欄は枠線の色が変わります。その下にトグル）、左下に一致した行（Matched）、右下に選択行の前後（View）を出します。条件を変えると短い待ち時間のあと自動で検索し直します。置換欄に文字があると、View に `-` / `+` の差分も出ます。

| キー | 動作 |
| --- | --- |
| `Tab` / `Shift+Tab` | 次 / 前の欄へ |
| `↑` `↓` / `Ctrl+K` `Ctrl+J` / `PgUp` `PgDn` | 一致した行を選ぶ |
| `Enter` | 選んだ行をそのファイルで開く |
| `Ctrl+X`（`Alt+X`） | 選んだ行を置換の対象から外す / 戻す（外した行は `x` で表示） |
| `Alt+C` / `Alt+W` / `Alt+R` / `Alt+P` | 大文字小文字の区別 / 単語単位 / 正規表現 / 置換で大文字小文字を保持 |
| `Alt+1` | 選んだ行だけを置換（パネルは閉じず、次の一致へ進む） |
| `Alt+Enter` | 対象の行を全置換 |
| `Esc` | 閉じる |

- 全置換は対象のファイルをバッファとして開いて置換します。保存するまでディスクは変わらず、`u` / `Ctrl+Z` で元に戻せます。
- 正規表現が有効なときは、置換欄で `$1` などのキャプチャを使えます。無効なときの `$` はそのままの文字です。
- 検索結果が 5000 件を超えたときは、条件を絞るまで全置換できません。
- 検索対象は Git の管理下（未追跡で ignore されていないものを含む）のテキストファイルです。Git の外ではビルド用ディレクトリを除いて探します。開いているバッファの未保存の内容も検索します。
- `:grep -x '*.lock,dist/**' -i '*.go' foo` と `:replace foo => bar` の引数は、各欄に入れた状態で窓を開きます。引数の無い `:grep` / `:replace` は前回の条件のまま開きます。

### 全文検索の除外・包含

「Include」「Exclude」欄にはカンマ区切りの glob を書きます（例: `*.lock,dist/**`）。`:grep` / `:replace` では `-x` / `--exclude=`（除外）と `-i` / `--include=`（包含）でも指定できます。初期値は `[search]` 設定の値です。常に効かせたい指定は `~/.config/shijimi-editor/config.toml` か `.shijimi-editor/config.toml` に書きます。

```toml
[search]
exclude = ["*.lock", "dist/**"]
include = []
```

## エージェント連携

### Claude Code の IDE 連携

shijimi は Claude Code の IDE 連携プロトコル（VS Code 拡張や claudecode.nvim と同じもの）に対応しています。起動すると 127.0.0.1 の空きポートで WebSocket の MCP サーバーを立て、ロックファイル `~/.claude/ide/<port>.lock`（0600、`CLAUDE_CONFIG_DIR` があればその下の `ide/`）に接続先と認証トークンを書きます。終了時に消します。

shijimi のターミナルパネルで `claude` を起動すると、環境変数 `CLAUDE_CODE_SSE_PORT` `ENABLE_IDE_INTEGRATION=true` `FORCE_CODE_TERMINAL=true` により自動で接続します。外のターミナルで動く Claude Code は、作業ディレクトリが shijimi のルート配下なら `/ide` で選べます。

エージェントが使える道具:

| 道具 | 内容 |
|------|------|
| `getCurrentSelection` / `getLatestSelection` | 選択範囲（なければカーソル位置）とファイル |
| `getOpenEditors` / `getWorkspaceFolders` | 開いているファイル / ルート |
| `getDiagnostics` | LSP の診断（URI 省略で全ファイル） |
| `openFile` | ファイルを開く（`startText` / `endText` で範囲選択） |
| `openDiff` | 変更を差分で表示。**`y` で承認、`n` か `Esc` で却下**。ファイルは承認後に Claude Code が書き込みます |
| `closeAllDiffTabs` / `close_tab` | 待っている差分を却下して閉じる |
| `checkDocumentDirty` / `saveDocument` | 未保存の確認 / 保存 |

- 選択範囲やカーソルが動くたびに `selection_changed` を送ります。
- 接続中は `Space a`（現在の文脈をエージェントへ送る）が貼り付けではなく `at_mentioned` を送ります。接続していないときは、これまでどおりプレビューを出してターミナルへ貼り付けます。
- 認証トークンの無い接続やブラウザ（`Origin` ヘッダー付き）からの接続は拒否します。

### 制御用ソケット

実行中の shijimi は Unix ソケット（0600）を作り、環境変数 `SHIJIMI_SOCKET` で場所を伝えます。ターミナルパネル内のシェルから次を実行できます。IDE 連携に無い操作だけを残しています。

`SHIJIMI_SOCKET` が無いとき（ターミナルマルチプレクサ herdr のキーに割り当てたシェルコマンドなど。herdr は自分の変数しか渡しません）は、`shj` が起動中の shijimi を自分で探します。ソケットは `$XDG_RUNTIME_DIR/shijimi-<uid>/<pid>.sock`（nightly 版は `shijimi-nightly-<uid>`。`XDG_RUNTIME_DIR` が無ければ一時ディレクトリの下）にあり、herdr の中（`HERDR_ENV=1`）で起動した shijimi は、同じディレクトリに `herdr-<HERDR_WORKSPACE_ID>/<HERDR_PANE_ID>.sock` というリンクも作ります。herdr のワークスペースの中（`HERDR_WORKSPACE_ID` あり）の `shj` は、自分のペイン `HERDR_PANE_ID` のリンクか、そのワークスペースで 1 つだけ起動している shijimi を使います。herdr の外では、そのユーザーで 1 つだけ起動している shijimi を使います。接続できなくなったソケットは飛ばし、shijimi は終了時に自分のファイルを消します。見つからないときと複数あるときは、`shj` はエラーを書いて終了コード 1 で終わります（`SHIJIMI_SOCKET` で 1 つを指定してください）。

- `shj diff [path]`: 差分モード（比較元 `HEAD`）にする。`path` を付けるとそのファイルを diff 表示で開く
- `shj exec ":<コマンド>"`: `:` コマンドをそのまま実行する（例: `shj exec ":preview"`）。成功するとステータス欄の文を標準出力へ、失敗するとエラーの文を標準エラーへ書き、終了コード 1 にする。`:q` `:q!` `:wq` `:bc!` などの終了・破棄するコマンド、引数なしで選択画面を開くコマンド（`:o` `:theme` `:grep` `:replace` `:symbol` `:action`、番号以外の引数の `:pr`）、未保存の変更があるファイルの `:reload` と `:bc` は実行せずエラーを返す

- `shj point <path> <行>[-<終わりの行>] [一言]`: ファイルの行を指す（例: `shj point server.go 35-37 "タイムアウトを Store に渡す"`）。shijimi-editor はそのファイルを開き（差分モードの CHANGES にあるファイルは、その差分を開いて右側の行を指す）、カーソルを先頭の行へ移し、行を 3 秒だけ黄色にし、行の下に吹き出しで一言を出す。吹き出しは、エディタで次のキーを押すか（`Esc` は閉じるだけ）、次の指差しが来るまで残る。一言を省くと吹き出しは出さない。キーの行き先は変えない。ファイルが無い・行がファイルの外・画像・動画・PDF のときはエラー（終了コード 1）。行は 1 から数える
- `shj tour <file.json>`: エージェントが見てほしい所を順に並べたツアーを出す（`-` なら JSON を標準入力から読む）。JSON は止まる所の配列 `[{"path": "server.go", "line": "35-37", "text": "…"}, …]`。1 つ 1 つは `shj point` と同じ見た目で、吹き出しの見出しは `Tour 2/5`（一言の無い所も、見出しとキーだけの吹き出しを出す）、行の黄色は次の所へ移るまで残る。エディタにキーがあって Normal モードのとき、`n` で次へ、`p` で前へ進み、`q` で終わる（最後の所の `n` でも終わる）。ふだんの `n` と `p` はツアーを終えると戻る。`Esc` は吹き出しを閉じるだけで、状態行の `TOUR 2/5` は残る。始める前に全部の所を確かめ、出せない所があれば、その所を書いたエラー（終了コード 1）にして何も変えない。新しいツアーは動いているツアーを置き換える

- `shj mark add <path> <行> <一言>` / `shj mark list` / `shj mark clear [path]`: 行に「後で見て」の印を残す・印を一覧する（`path:行: 一言` で 1 行ずつ）・全部か 1 ファイルの印を消す。印のある行は、行番号の左に紫の `◆` が出て、行のすぐ下に一言の行が 1 行はさまる。CHANGES にはファイルごとの印の数（`◆2`）が出る。`]m` / `[m` で印をたどり、`Space k d` でカーソルの行の印を消し、`Space k l` で一覧を出す。印は人が消すまで残り、shijimi-editor を閉じても残る。印はフォルダごとに利用者の状態のディレクトリ（`~/.local/state/shijimi-editor/marks/`）に保存し、リポジトリには書かず、GitHub にも送らない。印は行の番号と本文を覚え、ファイルが変わったら近くの同じ本文の行へ移る。行は 1 から数える。ファイルが無い・行がファイルの外・画像・動画・PDF・一言が無いときはエラー（終了コード 1）

第 1 引数が `diff` / `exec` / `point` / `tour` / `mark` / `skill` のときはサブコマンドとして扱います。同名のファイルは `./diff` のように書きます。

`shj skill install [書き出し先]` は、このコマンドの使い方を書いたスキル（`SKILL.md`）を書き出します。書き出し先を省略すると `~/.claude/skills/shijimi/` に書きます。

> `shj open` と `shj status` は IDE 連携（`openFile` / `getOpenEditors` / `getCurrentSelection`）に置き換えて削除しました。

### ターミナルマルチプレクサの中で

ターミナルマルチプレクサの中で shijimi を動かしていて、`config.toml` の `[experimental]` の `multiplexer` が `true`（既定値は nightly 版が `true`、安定版が `false`。古いキー `herdr` も同じキーとして読みます）で、そのマルチプレクサに対応しているとき、``Ctrl+` ``・`Space t`・`:sh`・`:sh <コマンド>`・`:run`・`:!` はターミナルパネルの代わりにマルチプレクサのペインを使います。ペインの中で動かしたエージェントの状態検出・通知・復元はマルチプレクサに任せられます。

どのマルチプレクサを使うかは `[terminal]` の `multiplexer` で決めます。値は `"auto"`（既定）・`"herdr"`・`"tmux"`・`"zellij"`・`"cmux"`・`"none"` です。`"auto"` は、shijimi の親プロセスをたどり、最初に見つかったマルチプレクサ（入れ子のときは一番内側。たとえば herdr の中の tmux なら tmux）を使います。見つからないときと、kisui-terminal のターミナルの中では、ターミナルパネルです。`"none"` はいつもターミナルパネルを使います。今は herdr・tmux・zellij・cmux（macOS だけ）に対応しています。対応するマルチプレクサが無いとき、または `multiplexer = false` のときは、今までどおりターミナルパネルを使います。

この節の以降は [herdr](https://herdr.dev)（`HERDR_ENV=1`）の説明です。tmux は最後に書きます。

- 初回は、shijimi のペインの真下（`herdr pane split`）にワークスペースの root でペインを作り、`SHIJIMI_SOCKET` と IDE 連携の環境変数を渡して、焦点を移します。2 回目以降は同じペインを再表示し、終わっていたら新しく作ります。もう一度キーを押すと隠れ（shijimi のペインをズーム）、ペインの中で `shj exec ":sh hide"` を実行しても隠れます。ペインが出ているときは、そのキーで焦点も移ります。戻るには herdr のキー（既定は `Ctrl+B` `k`）を使います。
- `:sh <コマンド>` はペインでコマンドを実行します。`Space a` はペインに文脈を Enter 無しで貼ります（IDE 連携がつながっているときの `at_mentioned` は今のままです）。
- ペインは `exit` か herdr の `Ctrl+B x` で終わり、shijimi は終了時に自分が作ったペインを閉じます。
- ペインの画面・スクロール・マウスでのコピー・OSC 52 は herdr のもので、shijimi 自身のキー（`Ctrl+Q`・``Ctrl+` ``）はペインの中では効きません。

tmux 3.1 以降（`TMUX` あり）でも同じように動きます。ペインは shijimi のペイン（`TMUX_PANE`）の下に `tmux split-window -v -l 30%` で作り、環境変数は `-e` で渡します。隠す・出すは shijimi のペインのズーム（`resize-pane -Z`）で、文字は `send-keys` で送り、shijimi の終了時に `kill-pane` で閉じます。ペインから戻るには tmux 自身のキー（プレフィックスのあと矢印キー）を使います。shijimi は tmux のキーを設定しません。

zellij 0.44 以降（`ZELLIJ` あり。0.45.1 で確認）でも同じように動きます。ペインは shijimi のペインの下に `zellij action new-pane --direction down` で作り、環境変数を渡すためにシェルを `env` 経由で起動して、フォーカスを移します（`focus-pane-id`）。隠す・出すは shijimi のペインへの `toggle-fullscreen` で、文字は `write-chars`（コマンド行）と `paste`（文脈）で送り、shijimi の終了時に `close-pane` でペインを閉じます。どの操作も `--pane-id` でペインを指すので、フォーカスがどこにあっても働きます。zellij にはタイル状のペインの大きさを決める方法が無いので、新しいペインは高さの半分になります（30% ではありません）。ペインから戻るには zellij のキー（既定で `Alt+Up`、または `Ctrl+P` のあと矢印キー）を使います。zellij のキーやレイアウトは shijimi では設定しません。

cmux（macOS だけ。`CMUX_WORKSPACE_ID` と `CMUX_SURFACE_ID` あり）でも同じように動きますが、次の違いがあります。ペイン（cmux の「surface」）は shijimi の surface の下に `cmux new-split down --surface <shijimi の surface> --focus true --command ...` で作ります。`new-split` には作業ディレクトリも環境変数の指定も無いので、cmux が新しいペインのシェルに打ち込むコマンドを `cd <root> && exec env <環境変数> <シェル>` にしています（ペインにそのまま見えます）。文字は `cmux paste`（実行するコマンド行は続けて `cmux send-key enter`）で送り、shijimi の終了時に `cmux close-surface` でペインを閉じます。cmux にはズームが無いので、ペインを隠す操作は shijimi の surface へフォーカスを戻すだけです。ペインは画面に残り、次の ``Ctrl+` `` でまたフォーカスがペインへ移ります。自分で shijimi へ戻るには、cmux のペイン移動のキーを使います。Linux では選ばれません。cmux のコマンドは CLI のドキュメントとソースから書いたもので、実際の cmux ではまだ試していません。


## 説明書とホームページの編集

説明書は [MkDocs Material](https://squidfunk.github.io/mkdocs-material/) で `website/manual/` から作ります。ホームページは `website/home/` の素の HTML です。`main` に push すると GitHub Actions が両方を GitHub Pages に公開します。ホームページは `/kisui-terminal/shijimi-editor/` に、説明書はその `manual/` の下に置きます。説明書を手元で確認するには、`apps/editor/` で次を実行します。

```sh
pip install -r website/manual/requirements.txt
mkdocs serve --config-file website/manual/mkdocs.yml
```

説明書は、ページごとに英語（`名前.en.md`、既定）と日本語（`名前.ja.md`）を置きます。片方を変えたら、もう片方も変えてください。`website/manual/check-translations.sh` が、全ページに両方の言語があることと構造が同じことを確かめ、CI がプルリクエストで実行します（片方の言語だけが変わったときも失敗します。誤字の修正など、翻訳が要らないときは、プルリクエストのタイトルに `[skip-i18n-check]` を入れるとその部分を飛ばせます）。

ホームページのスクリーンショットとデモ動画（`website/home/images/`）は [vhs](https://github.com/charmbracelet/vhs) で撮ります。画像と mermaid の図は Kitty graphics protocol が要るので、kitty で撮ります。画面を変えたら `website/home/screenshots/record.sh`（Nix が要ります）を実行して撮り直してください。場面は `website/home/screenshots/tapes/`（vhs）と `website/home/screenshots/kitty/`（kitty）に書いてあります。

## ライセンス

[MIT](LICENSE)
