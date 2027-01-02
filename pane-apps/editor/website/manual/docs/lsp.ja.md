# LSP

言語サーバー（LSP）を使って、次の機能を提供します。

| 機能 | キー |
| --- | --- |
| 診断 | `]d` / `[d` で移動、`Space l d` で一覧 |
| 補完 | 自動。`Ctrl+X` / `Ctrl+Space` で手動 |
| ホバー | `K` |
| シグネチャヘルプ（引数の表示） | 自動。`Space l p` で手動 |
| 定義へ移動 | `gd` |
| 参照 | `gr` |
| 名前の変更 | `Space l r` |
| コードアクション（クイックフィックス・リファクタリング） | `Space l .` |
| シンボル一覧（ファイル内） | `Space l s` |
| シンボル検索（プロジェクト全体） | `Space l S` |
| 整形 | `Space l f` |

## コードアクション

`Space l .`で、カーソル位置で使えるコードアクションを一覧にします。選ぶと適用します。

- 診断のヒント（例：gopls の「Loop can be simplified using slices.Contains」）の直し方は、この一覧に出ます。
- 選択があるときは、選択した範囲のコードアクションを出します。選択がなく、カーソルが診断の範囲の外にあるときは、カーソルの行にある診断を使います。
- 変更は保存しません。確認してから `Ctrl+S` で保存してください。

## シンボル一覧

`Space l s`で、開いているファイルの関数・型・変数などを一覧にします。選ぶとその行へ移動します。

- 一覧には種類（関数・型・変数など）と行番号が出ます。入れ子のシンボルは、外側の名前も一緒に出ます。
- 入力で絞り込めます。

`Space l S`は、プロジェクト全体からシンボルを名前で探します。

- 名前を入力すると、言語サーバーに問い合わせて一覧を作ります。入力が止まってから問い合わせます。
- 選ぶとそのファイルを開いて、定義の行へ移動します。

## ホバーの窓

`K` やマウスで出すホバーの窓は、セクションに分かれています。

- **Diagnostic**: その位置の診断（エラー・警告など）。見出しの横に重さが色付きで出ます。診断の出どころ（例：`compiler(UnusedVar)`）は、説明のページがあればリンクになります。
- **Signature**: 型や関数のシグネチャ（コード）。
- **Doc**: 説明の文。URL と Markdown のリンクは、クリックするとブラウザで開きます。

セクションのあいだは横線で区切られます。見出しの左の `●` が今のセクション、`○` がほかのセクションです。ホバーの情報が無くても、診断があれば窓が出ます。

窓が開いている間は、次のキーが使えます（窓の一番下の行にも出ます）。ほかのキーを押すと窓が閉じます。

| キー | 動き |
| --- | --- |
| `Tab` | 次のセクションへ。最後の次は最初に戻ります。選んだセクションの種類は覚えておき、次に開く窓はそこから始まります |
| `y` | 今のセクションだけをコピー（診断はメッセージ、シグネチャはコード、説明は文） |
| `Ctrl+D` / `Ctrl+U` | スクロール |
| `z` | 窓をエディタの真ん中に大きく出す（エディタの 2/3 ほど）。もう一度押すと戻ります |

見出しの右端のコピーのアイコンをクリックしても、そのセクションをコピーできます。見出しをクリックすると、そのセクションが今のセクションになります。

## マウスでホバーを出す

エディタ上の単語にマウスを乗せて 0.5 秒止めると、その位置のホバーが出ます。カーソルは動きません。

- ポップアップはマウスの位置に出ます。ポップアップの上にマウスがある間は閉じず、ホイールでスクロールできます。
- マウスが単語（同じ単語の別の文字へ動かしても閉じません）とポップアップの外へ出る、ポップアップの外でクリックする、キーを押すと閉じます。
- ポップアップの中で左ボタンを押してドラッグすると、中の文を選べます。ボタンを離すと選んだ文がクリップボードにコピーされます（ターミナルのパネルと同じ）。ポップアップは閉じず、ドラッグはポップアップの端で止まります。見出しの行と区切りの線はコピーに入りません。
- エディタにフォーカスがあるときだけ開きます。[ホバーの窓](#ホバーの窓)のキーのほかは、キーを押すと閉じます。
- 言語サーバーが未起動のとき、ホバー情報がないとき、エラーのときは何も表示しません。
- `[editor]` の `mouse-hover = false` で無効にできます（[設定ファイル](config.ja.md)）。無効にすると、ボタンを押さないマウス移動のイベントも受け取りません。

## 組み込みの設定

次の言語サーバーの設定を組み込んでいます。サーバーが PATH にあれば、設定なしで動きます。

| 言語 | サーバー |
| --- | --- |
| Go | `gopls` |
| Rust | `rust-analyzer` |
| TypeScript / JavaScript（JSX・TSX を含む） | Go 版の TypeScript 7（`tsgo`）があればそれ、無ければ `typescript-language-server`（[下](#typescript-7-tsgo)） |
| Python | `pylsp` |
| C / C++ | `clangd` |
| Nix | `nil` |
| Haskell | `haskell-language-server-wrapper` |
| Lua | `lua-language-server` |
| Bash | `bash-language-server` |
| Zig | `zls` |
| TOML | `taplo` |
| YAML | `yaml-language-server` |
| JSON | `vscode-json-language-server` |

組み込みの `gopls` には `config = { semanticTokens = true }` が入っていて、semantic tokens は初期値で有効です。止めるときは、設定に `[language-server.gopls.config]` を書いて `semanticTokens = false` にします。

`config` は組み込みの設定とキー単位でマージされ、書いた値が優先されます。入れ子の表は再帰的にマージし、配列は置き換えます。たとえば `config = { gofumpt = true }` だけを書いても、`semanticTokens = true` は残ります。

### TypeScript 7（tsgo） {#typescript-7-tsgo}

TypeScript・JavaScript（TSX・JSX を含む）は、Go 版の TypeScript 7 が入っていれば、設定なしでそれを使います。組み込みのサーバーは `tsgo` で、`args = ["--lsp", "--stdio"]` です。起動するコマンドは、次のうち最初に見つかったものです。

1. PATH にある `tsgo`。この名前は Go 版だけが使うので、版は確かめません。
2. PATH にある `tsc` のうち、`tsc --version` が `Version 7` 以上のもの。Nix などは TypeScript 7 を `tsc` という名前で入れます。旧版（6 まで。Node.js 版）の `tsc` は言語サーバーとして起動しません。

どちらも無ければ、従来どおり `typescript-language-server --stdio` を使います。それも入っていないときのエラーも、今までと同じです。

- **探すとき**: そのセッションで TypeScript・JavaScript のファイルを初めて開いたとき。他のファイルを開くときや、エディタの起動時には、何も増えません。`tsc --version` は裏で実行するので、入力と描画は止まりません。期限は 2 秒で、それまでに答えない `tsc` は Go 版ではないとみなします。答えが出るまで、そのファイルは TypeScript のサーバーに開かれていません（ホバーなどは、サーバーの起動中と同じく「対応していない」になります）。ステータス行にも、そのサーバーは出ません。答えは `:lsp-restart` まで覚えておきます。
- **効く設定**: 自動で選んだときも `language-servers = ["tsgo"]` と書いたときも、起動するコマンドがどちらでも、`[language-server.tsgo]` のもの（`args`・`environment`・`config`）です。`[language-server.typescript-language-server]` の `config` は渡りません。
- **自分のコマンド**: 自分の `~/.config/shijimi-editor/languages.toml` の `[language-server.tsgo]` に `command` を書くと、`tsgo` や `tsc` を探さず、そのコマンドをそのまま使います。見つからなければエラーで、`typescript-language-server` には切り替えません。
- **`typescript-language-server` のままにする**: その言語（`typescript`・`tsx`・`javascript`・`jsx`）に `language-servers = ["typescript-language-server"]` と書きます。`[language-server.typescript-language-server]` に何か書いた場合も（`config` だけでも、自分の設定フォルダでもプロジェクトの `.shijimi-editor/`（`languages.local.toml` も）でも）、従来サーバーのままにします。その `config` は `tsgo` には渡らないからです。
- **Go 版を明示する**: `language-servers = ["tsgo"]` と書きます。`tsgo` が無くても、版が 7 以上の `tsc` があればそれを使います。どちらも無ければエラーです。

```toml
# ~/.config/shijimi-editor/languages.toml
[[language]]
name = "typescript"
language-servers = ["typescript-language-server"]   # .ts は Node.js 版のサーバーのままにする
```

開いているファイルが使うサーバーは、開いたときに決まります。Go 版を入れた後や、`language-servers`・`[language-server.tsgo]`・`[language-server.typescript-language-server]` を変えた後は、`Space l R` で開いているファイルにも選び直します。`Space o r` では、その後に開いたファイルにだけ効きます。

## semantic tokens による色付け

言語サーバーが semantic tokens を返すと、その色がエディタの色（字句解析による色）の上に重なります。型名と変数名、`return` や `if` などの制御キーワードとそれ以外のキーワードが、VS Code の Dark+ / Light+ と同じように塗り分けられます。

- 字句解析の色は常に付いています。言語サーバーの起動待ちや、編集のあとに結果を取り直している間も、色が消えることはありません。編集していない行は、前の結果の色が残ります。
- 言語サーバーが無い、または semantic tokens に対応していないときは、字句解析の色だけで表示します。
- どの言語サーバーでも同じ仕組みで色が付きます。色の対応はテーマごとに決まっていて、テーマを切り替えると semantic tokens の色も変わります。対応表に無い種類（文字列・数値・コメントなど）は、字句解析の色のままです。
- semantic tokens を止める設定は、言語サーバーごとにあります。gopls なら `semanticTokens = false` です（上を参照）。

## 設定の書き方

設定は、Helix と同じ書き方の `languages.toml` に書きます。
Helix から移る人は、`languages.toml` を `~/.config/shijimi-editor/` にコピーして、下の表に無い項目を消してください。shijimi-editor が読まない項目は無視して、警告を出します（[設定ファイル](config.ja.md#知らない項目は無視します)）。
読み込む場所と順番は [設定ファイル](config.ja.md) にあります。

```toml
# ~/.config/shijimi-editor/languages.toml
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

対応しているキーは次のとおりです。

| セクション | キー |
| --- | --- |
| `[language-server.*]` | `command` `args` `config` `environment` |
| `[[language]]` | `name` `language-id` `file-types` `roots` `language-servers` `indent.tab-width` `indent.unit` `formatter` |

`roots` は、言語サーバーを始めるフォルダを決めるファイルの名前です。ファイルのあるフォルダから、開いたフォルダまで上にたどって探します。先に書いた名前を優先し、それがどこにも無いときだけ次の名前を探します。例えば Rust は `["Cargo.lock", "Cargo.toml"]` なので、Cargo のワークスペースのどのクレートを開いても、`Cargo.lock` のあるフォルダで始めた 1 つの `rust-analyzer` を使います。

`[language-server.*]` の `command`・`args`・`environment` と `formatter` は、エディタが動かすものを決めるので、自分の `~/.config/shijimi-editor/` からだけ読みます。プロジェクトの `.shijimi-editor/languages.toml` に書くと間違いです（[設定ファイル](config.ja.md#ファイルに間違いがあるとき)）。プロジェクトでは、手元にある言語サーバーから選ぶこと（`language-servers`）と、その `config` を書けます。

```toml
# .shijimi-editor/languages.toml
[language-server.gopls]
config = { gofumpt = true }

[[language]]
name = "go"
language-servers = ["gopls"]
```

## インデントの幅

インデントの幅と、タブの見える幅は、`[[language]]` の `indent.tab-width` の 1 つで決まります。1 から 16 までの数で書きます。

```toml
# ~/.config/shijimi-editor/languages.toml
[[language]]
name = "typescript"
indent = { tab-width = 4 }
```

- スペースで書く言語では、1 段のスペースの数です。
- タブで書く言語（Go など）と、タブで書かれたファイルでは、タブの見える幅です。
- 書かないときは、TypeScript・JavaScript（TSX・JSX を含む）・JSON・YAML・CSS・Nix・TOML・シェルは 2、ほかの言語は 4 です。

Tab・改行・`>` / `<` と、言語サーバーの整形（`Space l f`）は、同じインデントを使います。右下の `スペース: 2` が、今のインデントです。タブで書かれたファイルでは、タブでインデントします。Go と Makefile はいつもタブです。

設定を変えたら、エディタを開き直すか、`Space o r`（設定の再読み込み）の後に `Space l R`（言語サーバーの再起動）を押します。開いているファイルにも新しい設定が効きます。

開いたファイルのスペースの数は見ません。4 文字で書いた TypeScript のファイルも、設定に書かなければ、整形で 2 文字になります。

タブとスペースのどちらを使うかも決めたいときは、`indent.unit` を書きます。`unit = "\t"` はタブ、`unit = "  "` はスペース 2 文字で、ファイルの書き方より優先します。

## formatter で整形する

`Space l f` は、ふつう言語サーバーに整形を頼みます。
言語サーバーとして動かない整形ツール（oxfmt、nixfmt など）を使いたいときや、言語サーバーが 2 つ以上あって整形に使うものを選びたいときは、`[[language]]` に `formatter` を書きます。
`formatter` がある言語では、言語サーバーより `formatter` を優先します。

```toml
[[language]]
name = "typescript"
formatter = { command = "oxfmt", args = ["--stdin-filepath", "%{buffer_name}"] }

[[language]]
name = "nix"
formatter = { command = "nixfmt" }
```

- `args` の中の `%{buffer_name}` は、整形するファイルのパス（プロジェクトのルートからの相対パス）に置き換えます。
- コマンドはプロジェクトのルートで動かします。
- バッファの中身（保存前の内容も含む）を標準入力に渡し、標準出力を新しい中身にします。
- 変わった行だけを置き換えるので、カーソルとスクロールの位置は動きません。整形は 1 回の元に戻す（`u` / `Ctrl+Z`）で戻せます。
- コマンドが 0 以外で終わったとき、コマンドが見つからないとき、10 秒で終わらないときは、バッファを変えません。標準エラー出力の 1 行目をステータス行に出します。
- 保存したときの自動整形はありません。自動保存のたびに入力中の文字が動くためです。整形は `Space l f` で行います。

## 再起動

| コマンド | 動作 |
| --- | --- |
| `Space l R` | 言語サーバーを再起動 |
| `Space o r` | 設定ファイルを読み直す |

## シグネチャヘルプ（引数の表示）

関数の `(` や引数の `,` を打つと、関数の引数一覧をカーソルの1行上に出します。今の引数は太字です。

- `)` か `Esc` で消えます。カーソルが別の行に移っても消えます。
- 手動では、`Space l p` で出せます（挿入中でなくても使えます）。`Ctrl+Shift+Space` は端末が `Ctrl+Space` と同じ信号で送るため、使えません。
- 自動で出す文字は、言語サーバーが知らせる `triggerCharacters` です。知らせないときは `(` と `,` です。
