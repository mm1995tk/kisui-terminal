# 設定ファイル

設定ファイルは TOML で書きます。`languages.toml` は Helix と互換があります。Helix から移る人は、`languages.toml` を `~/.config/shijimi-editor/` にコピーしてください。

## 読み込む順番

次の順に読み込みます。後のものが優先されます。

1. 組み込みの既定値
2. `~/.config/shijimi-editor/` の `config.toml`、その次に `config.local.toml`。`languages.toml`、その次に `languages.local.toml`
3. プロジェクトの `.shijimi-editor/` の `config.toml`、その次に `config.local.toml`。`languages.toml`、その次に `languages.local.toml`

`~/.config` は、`$XDG_CONFIG_HOME` があればその場所です。macOS も含めて、OS を問わずこの場所から読みます（`~/Library/Application Support` からは読みません）。

- `languages.toml` には言語サーバーを書きます（[LSP](lsp.md)）。
- `config.toml` にはそれ以外を書きます（このページ）。
- 実行中に `:config-reload` を実行すると、読み直します。
- 間違いのあるファイルがあると、shijimi-editor は起動しません。知らない項目は警告だけです（[ファイルに間違いがあるとき](#ファイルに間違いがあるとき)）。
- `[agent]` はユーザー自身の `config.toml` と `config.local.toml`（`~/.config/shijimi-editor/`、または下の nightly 版のディレクトリ）からだけ読みます（[AI エージェント連携](agent.md)）。
- エディタが動かすコマンドも、ユーザー自身のフォルダからだけ読みます。`[language-server.*]` の `command`・`args`・`environment`、`[[language]]` の `formatter`（[LSP](lsp.md)）、`editor.mermaid-command`（[プレビュー](preview.md)）です。言語が使う言語サーバーを選ぶこと（`language-servers`）と、言語サーバーの `config` は、プロジェクトでも書けます。
- `[pr.hosts]`（プルリクエストのホストの種類。どのコマンドを動かすかを選ぶ）も、ユーザー自身のフォルダからだけ読みます（[差分モード](review.md#gitlab-のマージリクエスト)）。
- `config.nix`・`languages.nix` は読みません。設定は TOML で書いてください（home-manager では `settings` と `languages` に書きます。[Nix と home-manager](nix.md)）。

## 手元だけのファイル

`config.local.toml`・`languages.local.toml` は、自分の手元だけで変えるものを書くファイルです。同じフォルダの `config.toml`・`languages.toml` より優先されます。

- home-manager が書き出す `config.toml`・`languages.toml` は読み取り専用です。そのマシンだけで変えたいものは `~/.config/shijimi-editor/config.local.toml` に書きます。
- プロジェクトの `.shijimi-editor/config.toml` は git で共有します。そのプロジェクトでの自分だけの設定は `.shijimi-editor/config.local.toml` に書き、手元だけのファイルをプロジェクトの `.gitignore` に入れてください。

```gitignore
.shijimi-editor/*.local.toml
```

どのファイルも、それより前に読んだものの上に重ねます。`.local` のファイルも、次のフォルダも、重ね方は同じです。

- 表（`[editor]`・`[search]`・`[keys.normal]` など）は項目ごとに重ねます。書かなかった項目は前の値のままです。ただし `environment`（`[agent]` と言語サーバーのもの）は丸ごと置き換えます。
- それ以外の値は、配列（`search.exclude`・`args`・`file-types` など）も含めて丸ごと置き換えます。
- `languages.toml` では、同じ名前の `[language-server.<名前>]` と、同じ `name` の `[[language]]` を項目ごとに重ねます。言語サーバーの `config` は表ごとに重ねます。
- ユーザー自身のフォルダからだけ読むもの（`[agent]`・`[keys]`・上のコマンド）は、`~/.config/shijimi-editor/config.local.toml` からも読みます。プロジェクトの `.shijimi-editor/config.local.toml` に書くと間違いです。

## フォルダの信頼

フォルダの中には、開くだけで使われるものがあります。プロジェクトの `.shijimi-editor/` の設定と、エディタが自分で動かす git に、リポジトリ自身の `.git/config` が指定するコマンド（filter、`textconv` などの差分のドライバ、フック、部分クローンが持たないファイルの中身の取得、`core.sshCommand` や credential helper などのリモートとのやりとりで動くコマンド）と、エディタがプルリクエストのために動かすコマンドがフォルダから読む設定（`glab` の `.git/glab-cli/config.yml`）です。これらを書いたのはフォルダを作った人で、あなたとは限りません。そこで VS Code のワークスペースの信頼と同じように、これらのどれかがあるフォルダは、開いたときに信頼するかを聞きます。

- **Trust**: いつもどおりに開きます。フォルダを信頼すると、その下のフォルダも信頼します。
- **Trust parent folder**: 1 つ上のフォルダを信頼します。その中のプロジェクト（たとえば `~/src`）は、どれも聞かずに開きます。
- **Don't trust**（または `esc`）: 制限モードで開きます。次に開いたときにまた聞きます。

制限モードでは、ステータス行に `制限モード` と出て、次のようになります。

- プロジェクトの `.shijimi-editor/` を読みません（`:config-reload` でも）。
- エディタが動かす git（ファイルの一覧・状態・差分モード）は、リポジトリの config のコマンドを使わず、フックも動かしません。
- リポジトリを変える git や、リモートとやりとりする git（checkout・switch・stash・pull・fetch など）は動かしません。
- エディタが動かすほかのコマンドは、決まった一覧が許すものだけを動かします。`gh` は、プルリクエストの一覧と取得、そのレビューのためのリクエストだけです（`gh pr checkout` は動かしません）。`tea` は、`origin` のサーバーの API へのリクエスト（`tea api --remote origin`）だけです。`glab` は、信頼するまで一切動かしません。そのため、GitLab のマージリクエストは提案パネルにも出ません。一覧に無いコマンドは動かしません。

編集・保存・検索・ターミナルは、そのまま使えます。VS Code の制限モードと違い、自分の設定の言語サーバーと formatter は動きます。これらはプロジェクトのコード（ビルドスクリプトや、JavaScript で書いた設定ファイル）を動かすことがあります。自分の git の設定（`~/.gitconfig`）にあるものは、聞く理由になりません。制限するものが無いフォルダは聞かずに開き（信頼するまでは、エディタが動かす git は制限モードと同じように読むだけで、リポジトリを変える git やリモートとやりとりする git は動かさず、あとからできたプロジェクトの設定は、読む前に聞きます。PR のレビューを開くときは、PR を fetch する前に信頼するかを聞きます。`:trust` で信頼するかを聞けます）、シングルファイルモード（`shj main.go`）は、信頼していないフォルダなら聞かずに制限モードで開きます。

信頼したフォルダは `~/.local/state/shijimi-editor/trusted-folders`（`$XDG_STATE_HOME` があればその下。nightly 版は `shijimi-editor-nightly`）に 1 行に 1 つずつあります。行を消すと、そのフォルダを信頼しなくなります。

## ファイルに間違いがあるとき

どれか 1 つのファイルに間違いがあると、`shj` は起動しません。間違い全部について、ファイルの場所・行・理由を出して、0 以外で終わります。

```
/home/me/.config/shijimi-editor/config.toml:3: editor.file-icons: true か false で書いてください（今は 文字列 です）
/home/me/.config/shijimi-editor/config.toml:8: ui-language: 値が正しくないか、この版の shijimi-editor では使えない値です。次のどれかで書いてください: en, ja
```

次のものが間違いです。

- TOML の書き方の間違い。
- 型の違い（数を書くところに文字を書いた、など）と、使えない値（`ui-language`、`[terminal]` の `multiplexer`、0 以下の `timeout`）。値が決まっている項目では、新しい版で足された値も、この版では使えないので止まります（メッセージに「値が正しくないか、この版の shijimi-editor では使えない値です」と出ます）。
- プロジェクトの `.shijimi-editor/config.toml`・`config.local.toml` に書いた `[agent]`・`[keys]`・`[pr]` と、プロジェクトの `.shijimi-editor/` のどのファイルかに書いた、エディタが動かすコマンド（言語サーバーの `command`・`args`・`environment`、`formatter`、`editor.mermaid-command`）。これらはユーザー自身のフォルダからだけ読みます。

以前のバージョンは、これらの間違いを黙って無視していました。更新したあと、今まで起動できたファイルで起動しなくなることがあります。出たメッセージの場所を直してください。

起動中の `:config-reload` で間違いが見つかっても、エディタは止まりません。今の設定のまま、最初の間違いをステータス行に出します。

## 知らない項目は無視します

この版が読まない項目は、間違いではありません。shijimi-editor は無視して起動します。新しい版用に書いた項目があっても古い版が起動するので、1 つのファイルを版の違う shijimi-editor で使えます。Helix にあっても shijimi-editor が読まない項目（`languages.toml` の `comment-token` など）も同じです。このマニュアルに載っている項目だけを読みます。

`keymap` はかつての設定項目です（`"vscode"` で VS Code 風の操作にできました）。VS Code 風の操作は廃止したので、`config.toml` に `keymap` が残っていても、この警告を出して今までどおり起動します。

- `shj` は、起動したときと `:config-reload` のあとに、無視した最初の項目（ファイルの場所と行つき）をステータス行に出します。
- kisui-terminal の設定（`[server]`・`[gui]`。`[[gui.machines]]` など）は、これらのファイルからは読みません。kisui-terminal は自分の設定ファイル `~/.config/kisui-terminal/config.toml`（nightly 版は `~/.config/kisui-terminal-nightly/config.toml`）を持っています。そちらへ移してください（kisui-terminal の README）。ここに残っているこれらの項目は、ほかの項目と同じく無視し、`shj` は最初の 1 つをステータス行に出します。

```
/home/me/.config/shijimi-editor/config.toml:4: editor.bogus: 知らない項目なので無視しました（新しい版の shijimi-editor 用かもしれません。この版は読みません）
```

## nightly 版

`shj-nightly`（[インストール](install.md)）は `~/.config/shijimi-editor/` の代わりに `~/.config/shijimi-editor-nightly/` を読むので、2 つの版で設定を分けられます。`~/.config/shijimi-editor-nightly/` が無い間は、代わりに `~/.config/shijimi-editor/` を読みます。nightly 版だけの設定にしたくなったら、ディレクトリを作ってください。プロジェクトの `.shijimi-editor/` は両方で同じです。

`[experimental]` には、リリースの前に試している途中の機能を置きます。キーの既定値は nightly 版では `true`、安定版では `false` です。キーは次のとおりです。

| キー | 意味 |
| --- | --- |
| `multiplexer` | ターミナルマルチプレクサの中で、ターミナルパネルの代わりにそのペインを使う。どれを使うかは `[terminal]` の `multiplexer`（[ターミナル](terminal.md#ターミナルマルチプレクサの中で)）。古い名前 `herdr` も同じキーとして読む |

`[terminal]` の `multiplexer` は、`[experimental]` の `multiplexer` が有効なときに、どのマルチプレクサのペインを使うかを選びます。

| 値 | 意味 |
| --- | --- |
| `"auto"`（既定） | shijimi が動いているマルチプレクサのうち一番内側のもの。kisui-terminal のターミナルのペインでは、そのペイン（そこでは `"none"` 以外のどの値でも同じ）。それ以外は shijimi の親プロセスをたどり、最初に見つかったマルチプレクサを使う。無ければターミナルパネル |
| `"herdr"` | herdr（`HERDR_ENV=1` が必要） |
| `"tmux"` | tmux 3.1 以降（`TMUX` が必要） |
| `"zellij"` | zellij 0.44 以降（`ZELLIJ` が必要） |
| `"cmux"` | macOS の cmux（`CMUX_WORKSPACE_ID` と `CMUX_SURFACE_ID` が必要）。ペインは隠せない |
| `"gui"` | kisui-terminal のペイン（kisui-terminal のワークスペースのターミナルのペインで動く shijimi-editor だけ。ほかではターミナルパネル） |
| `"none"` | マルチプレクサの中でも、いつもターミナルパネルを使う |

## config.toml の例

```toml
theme = "github_dark"
ui-language = "en"        # 画面の文字の言語。"en"（既定）または "ja"

[editor]
line-number = "relative"  # 行番号の表示
file-icons = true         # ファイルツリーとタイトルの行のコピーの Nerd Font アイコン。false で ▸/▾ と copy の文字
mermaid-command = "mmdc -q -i {in} -o {out} -b transparent -s 2"  # 空で無効
watch-files = true        # 他のプロセスによるファイル変更を反映する
mouse-hover = true        # 単語にマウスを乗せるとホバーを表示する

# インデントガイド（インデントごとの薄い縦線）。false で無効
[editor.indent-guides]
render = true

# 自動保存（既定で有効。編集が 1 秒止まると保存。名前のないファイルは対象外）
[editor.auto-save.after-delay]
enable = true
timeout = 1000            # ミリ秒

[search]
exclude = ["*.lock", "dist/**"]
include = []

[terminal]
multiplexer = "auto"      # "auto" / "herdr" / "tmux" / "zellij" / "cmux" / "gui" / "none"


# ~/.config/shijimi-editor/config.toml だけで有効
[agent]
command = "claude-agent-acp"
args = []

# ~/.config/shijimi-editor/config.toml だけで有効
[pr.hosts]
"git.example.com" = "gitlab"  # 自分で建てた GitLab のホスト名
"code.example.com" = "forgejo"  # 自分で建てた Forgejo のホスト名（Gitea は "gitea"）
```

## 項目

| 項目 | 説明 | 詳しいページ |
| --- | --- | --- |
| `theme` | テーマ | このページの「テーマ」 |
| `ui-language` | 画面の文字（ステータス行・コマンドパレット・提案パネル・エラー・`shj --help`）の言語。`en`（英語、既定）または `ja`（日本語）。`LANG` などの環境変数からは選びません。ほかの値は無視して英語になります。`:config-reload` で切り替わります。操作の名前（Space メニュー・`?` の一覧・コマンドパレット・キーの案内・窓の見出し）は、日本語でも英語のままです | — |
| `editor.line-number` | 行番号の表示。`absolute` または `relative`。`\` で反対の方式を出せる | — |
| `editor.file-icons` | ファイルツリーとタイトルの行のアイコン | [ファイルと検索](files.md) |
| `editor.mermaid-command` | mermaid を PNG にするコマンド | [プレビュー](preview.md) |
| `editor.watch-files` | 外部での変更を反映するか | [ファイルと検索](files.md) |
| `editor.indent-guides.render` | インデントガイドを描くか（既定 true） | — |
| `editor.mouse-hover` | マウスを乗せたときにホバーを表示するか | [LSP](lsp.md) |
| `editor.auto-save.after-delay` | 自動保存 | [ファイルと検索](files.md) |
| `editor.auto-save.on-switch` | 今は使いません。ワークスペースが別のフォルダへ切り替わるときに `kisui serve` が開いているファイルをどうするかを決めるものでしたが、`kisui serve` はファイルを編集しなくなりました。書いてあるファイルが読めなくならないよう、`save` か `discard` は受け付けます。自動保存を切っても必須ではありません | — |
| `[[language]]` の `formatter` | `:fmt` で動かす整形コマンド（languages.toml） | [LSP](lsp.md) |
| `search.exclude` / `search.include` | 全体検索の除外 / 包含 | [ファイルと検索](files.md) |
| `[keys.normal]` `[keys.insert]` `[keys.select]` | Helix モードのキーの差し替え（`~/.config/shijimi-editor/` だけ） | [編集（Helix モード）](editing-helix.md#キーの差し替え) |
| `agent.command` / `agent.args` / `agent.environment` | 提案パネルが使う ACP エージェント | [AI エージェント連携](agent.md) |
| `[pr.hosts]` | プルリクエストのホストの種類。`origin` の URL のホスト名に `"gitlab"`・`"forgejo"`・`"gitea"`・`"github"` のどれかを書く（`~/.config/shijimi-editor/` だけ）。書いていないホストは、`gitlab.com` が GitLab、`codeberg.org` が Forgejo、`gitea.com` が Gitea で、ほかは GitHub | [差分モード](review.md#gitlab-のマージリクエスト)（[Forgejo と Gitea](review.md#forgejo-と-gitea-のプルリクエスト)） |

## テーマ

組み込みのテーマは 3 つです。

| 名前 | 説明 |
| --- | --- |
| `dark-plus` | — |
| `github-dark` | 既定 |
| `light-plus` | — |

Helix のテーマ名も使えます。`github_dark*` は `github-dark` に、`github_light*` と `light` は `light-plus` に対応付けます。

切り替える方法は次の 3 つです。

- `config.toml` に `theme = "<名前>"` と書く。
- 実行中に `:theme <名前>` を入力する。名前を省略すると一覧が出ます。
- コマンドパレットの「Settings: Switch theme」を選ぶ。

## キーの差し替え

`[keys.normal]` `[keys.insert]` `[keys.select]` で Helix モードのキーを差し替えられます。書き方とコマンド名の一覧は [編集（Helix モード）](editing-helix.md#キーの差し替え) にあります。`~/.config/shijimi-editor/config.toml` からだけ読みます（プロジェクトの `.shijimi-editor/config.toml` では無効）。
