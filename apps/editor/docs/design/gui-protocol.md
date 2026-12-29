# GUI 版の設計：GUI と shj のプロトコル

GUI（kisui-terminal）と、その中で動く `shj` の設計書（Issue #270。親は #271）。決めているのは次の 2 つ。

1. GUI と `kisui serve` の間のプロトコル（JSON-RPC）と、ターミナルの中の `shj` との関係。
2. エディタの中身（`core`）と、TUI の描画（`ui/tui`）の境目。

GUI と `kisui` のコードは、このリポジトリの根にある（kisui-terminal。#600 で別のリポジトリに分け、2026-12 に 1 つに戻した）。この文書の `ui/gui/…` は根からの場所、`server/…` は根の `core/server/…`。`apps/editor/` の下にあるのは `core`・`ui/tui`・`ui/cli` などで、`shj` の側を受け持つ（shj の画面を GUI の部品で描く `apps/editor/ui/gui/backend` のことは [gui-screen.md](gui-screen.md)）。画面のデザインは扱わない。

GUI はターミナルマルチプレクサ（マシン・ワークスペース・ターミナルの欄）を受け持ち、編集は GUI のターミナルの欄の中で TUI の `shj` を動かして行う（#549〜#557）。GUI のファイルの欄（編集画面）と、そこへ画面を送る仕組みは #557 で外した。プロトコルの `major` は 4。

## 方針（決まっていること）

- GUI の殻は Tauri。画面は Web（WebView）。対応 OS は Linux と macOS。
- 中身の shj は Go のまま。将来 GPU で描くネイティブの画面にするときは、画面を描く部分だけを Rust で作り、shj とはこのプロトコルでつなぐ。だからプロトコルは Web にもネイティブにも使える形にする（ブラウザの API や DOM を前提にしない）。
- 編集は GUI のターミナルの欄（プライマリ）の中で動く TUI の `shj` がする。GUI は編集画面を持たず、キーやマウスを `kisui serve` に送って編集させることもしない。Helix 風のキー操作を GUI で作り直さない（#557）。
- GUI にしかできないもの（動画など）だけを、あとから GUI の欄として足す。
- 「ローカル」の shj も、リモートと同じプロトコルで話す。
- TUI は中身（`core`）と同じプロセスで動く。TUI は core の関数を直接呼び、core からの呼び出し（Port）も直接受ける。`kisui serve` は `core` を持たない。
- ターミナルは「画面に何を出すか」に変換しない。PTY の出力をそのまま GUI（coneko-term）に流し、入力もそのまま PTY に流す。
- GUI を閉じても、リモートの shj とシェルは動き続ける。7 日間（kisui-terminal の設定で変更可）どの GUI からもつながらなければ、shj は自分で止まる。
- 2 台の GUI が同じ shj につないだら、あとからつないだほうに引き継ぐ。

## 全体像

```
手元                                      各マシン（「ローカル」も同じ）
┌────────────────────┐                   ┌───────────────────────────────────────┐
│ GUI (Tauri + Web)  │  ssh の標準入出力    │ kisui attach ──┐ （ssh が切れたら終わる） │
│  ・サイドバー        │ ◀─── JSON-RPC ───▶ │              ▼ Unix ソケット          │
│  ・ターミナルの欄    │                   │ kisui serve （ssh から切り離して動く）   │
│  ・coneko-term    │                   │  ├ ワークスペース（フォルダ・ターミナル）│
└────────────────────┘                   │  ├ ターミナル管理（PTY・cwd の監視）    │
                                          │  └ ペインの中のコマンド                │
                                          └───────────────────────────────────────┘
                                                  ▲
ターミナルの中:  shj  =  core + TUI の描画  （同じプロセス、関数を直接呼ぶ）
```

- `kisui serve`：画面を持たない（headless）常駐プロセス。編集はせず、ワークスペースとターミナルだけを持つ。ユーザーごと・チャンネルごと（nightly は別）に 1 つ。
- `kisui attach`：ssh の先で動く小さな橋渡し。標準入出力と `kisui serve` の Unix ソケットをつなぐ。ssh が切れると終わるが、`kisui serve` は残る。
- ソケットの置き場所は今の制御用ソケットと同じ作り（`$XDG_RUNTIME_DIR/shijimi-<uid>/`、0700。nightly は `shijimi-nightly-<uid>`）。

## 1. 中身と TUI の描画の境目

| 部品 | 持つもの | 依存してはいけないもの |
| --- | --- | --- |
| 中身（`core`） | 編集・補完・LSP・差分・検索・エージェントなどの状態と、画面に出すもののデータ | bubbletea・lipgloss・`ui/` |
| TUI の描画（`ui/tui`） | データを文字のマス目にして描く。端末の大きさ、ペインの幅、ターミナルのパネル、マルチプレクサのペイン、端末の画像 | `internal/core/internal` の下のパッケージ（使えるのは `core` が公開した名前だけ） |

`core` の中のパッケージの分け方（`editor`・`feature`・`port`・`base`）と、UI に公開する名前の置き場所は [AGENTS.md](../../AGENTS.md) の「Rules that CI or tests enforce」にある。境目は `internal/core/deps_test.go` が見張る。`github.com/charmbracelet/x/ansi` だけは、Markdown のプレビューなどで端末のセルの幅を測る所が残るので、`core` から使ってよい。

TUI は `core` と同じプロセスで動く。`ui/tui` の `App` は、端末から届いた入力を `core` の入力に、外で起きたことを `core` の `Event` に直して `State.Update` に渡し、返ってきた `Effect` を実行する。

### core が知る相手は Port だけ

`core` は UI を 1 つのインターフェース `core.Port`（`internal/core/internal/editor/port.go`）でだけ知る。TUI では `App` がそれを満たす（`ui/tui/port.go`）。メソッドの条件は 2 つ。

1. **どの UI でも同じ意味になる。** 「クリップボードに書く」「終了してよい」「ターミナルでこの行を走らせる」のように、`core` は意味だけを伝える。どう見せるか、どこに出すか（内蔵のパネルか、マルチプレクサのペインか）は UI が決める。
2. **戻り値を待たない。** `core` は呼んだら先へ進む。答えが要るときは、UI が後から `Event` か `Layout` で `core` に返す。例外は、文言を訳して返す `Text` だけ。

できる UI とできない UI がある操作は、別の小さなインターフェースにする（今は無い）。

### 画面に出すもののデータ

`core` は描いた文字列を返さず、画面に出すものを**形**のデータで返す（`State.Screen`。型は `internal/core/internal/base/view`）。形は機能ごとではなく、次の 4 つと、その上下に付く 1 行の帯（`Bar`：見出し・状態行）だけ。UI は形を描くだけで、何の機能かは知らなくてよい。形を足すと、形で場合を分けている所の全部が golangci-lint（gochecksumtype）で止まるので、描き忘れない。

| 形 | 中身 | 使う所 |
| --- | --- | --- |
| `Text` | 見えている行と、行番号・カーソル・選択・画像・スクロールバー | エディタの本文、差分の片側、Markdown のプレビュー、画像、最初の画面、ポップアップの文章 |
| `Tree` | 入れ子の項目 | ファイルツリー、変更の一覧 |
| `List` | 項目の並び（キー・印・名前・説明・種類）と、選んでいる項目・並べ方 | 補完の候補、パレット、キーの一覧、検索に合った行（どれもポップアップの中） |
| `Split` | 2 つに分けた場所と、境目の名前 | サイドバー、並べた 2 つの区画、本文とプレビュー、差分の左右、検索の窓の中 |

画面に重ねて出すもの（補完・ホバー・パレットなど）は、`State.Popups` が**下から上への順**で返す。どれも同じ `Popup` で、描く前に `State.FitPopups` でスクロールと入力欄の幅を合わせる。

| `Popup` の中 | 中身 |
| --- | --- |
| `Name` | 種類の名前（`hover`・`palette` など）。UI は枠・余白・置き方をこれで選んでよい |
| `At` | 出す場所。文章の中の行と桁（`AtText`。カーソルや印に付くもの）か、画面の決まった場所の名前（`AtPlace`） |
| `Title`・`Hint` | 見出しと、下の案内（使えるキーなど） |
| `Fields` | 入力欄（見出し・文章・カーソルの位置・空のときの文言・見えている範囲） |
| `Body` | 中身。上の表の形の並び |

- 中身は `Body` の形だけで描ける。TUI は `ui/tui/internal/draw/popup.go` で名前ごとの枠を、`popupbody.go` で形を描く。マウスも、描いたものとその位置（`draw.Box`）から、押した所にあるものを探す。
- 形の中の押せる所（ホバーのセクションの見出し、コピーの印）は、`Bar` のボタンと同じく `Span.Link` に入れた操作の名前で、押すと `State.Press` に渡す。
- 状態行での確認（`confirm`）は、状態行（`Screen.Foot`）が問いの文を出す。答えの `y`・`n` と、それぞれがすること（`Body` の並び）は、TUI も画面も状態行のすぐ上に出し、押しても答えられる。ファイルの削除、保存していないものを閉じる・終わる、PR を開くときの確認は、全部これで聞く。`Enter` と、確認を出したのと同じキーは、答えにならない。

決まりは次の 4 つ。

1. **色は名前で伝える。** `syntax.keyword`・`diag.error`・`selection` のような、テーマの上の名前を使う（`internal/core/internal/base/style`）。名前を端末の色に直すのは TUI。
2. **行は「文字列とスタイルの区間」の並び。** 見えている行だけを入れる。
3. **位置は「ペインの中の行と桁」。** 画面全体の座標は TUI が持つ。バッファの中の位置は、行番号と、その行の中の文字（rune）の番号。
4. **形の中の文言は、訳した後の文字列。** Port の `Text` で UI の言葉に直し、本文のほかは制御文字を見える印に替えて入れる。形になる前のデータ（`core.Status` など）は、キーと値（`internal/core/internal/base/msg` の `Msg`）で持つ。

## 2. プロトコル

### 土台

- **JSON-RPC 2.0**。要求（`id` あり）・通知（`id` なし）・応答・エラーの形は標準どおり。
- **ssh の標準入出力の上**で送る。標準入力が GUI → shj、標準出力が shj → GUI。標準エラー出力はログ用で、プロトコルに混ぜない。
- **分け方（framing）**：最初は「1 行 1 メッセージ」の JSON（改行区切り。JSON の文字列の中の改行は `\n` にエスケープされるので衝突しない。ACP と制御用ソケットと同じ作り）。`session.hello` で `encoding` を決めるので、あとで MessagePack（長さ付き）に変えられる。メソッドとパラメータの形は変えない。
- **始まりの目印**：ssh で入ると、ログインシェルが標準出力に何か出すことがある（motd など）。`kisui attach` は最初に 1 行 `@@shj-rpc 1@@` を出す。GUI はこの行より前を捨てる。
- **名前**：`領域.動作`（`session.hello`、`term.input`）。**向き**は「→ shj」（GUI から）と「← GUI」（shj から）で書く。
- **エラー**：標準のコードに加えて次を使う。

| コード | 名前 | 意味 |
| --- | --- | --- |
| -32001 | `incompatible_protocol` | プロトコルの major が合わない |
| -32002 | `not_owner` | 引き継がれたあとの古い GUI が要求した |
| -32003 | `not_found` | ワークスペース・ターミナル・ファイルが無い |
| -32004 | `denied` | 権限が無い、またはワークスペースの外 |
| -32005 | `busy` | 上限を超えた、またはターミナルでプログラムが動いている |

### つなぐ・引き継ぐ・切れる

| メソッド | 向き | パラメータ → 結果 |
| --- | --- | --- |
| `session.hello` | → shj | `{protocol: {major, minor}, client: {name, version, kind: "web"\|"native"}, encoding: ["json", "msgpack"], resume?: {serverId, rev}}` → `{protocol, encoding, shj: {version, commit, channel}, serverId, startedAt, supersedes?: {client, connectedAt}, capabilities: [...], workspaces: [...], rev}` |
| `session.bye` | → shj | `{}` → `{}`。GUI を閉じるとき。shj とシェルは止めない |
| `session.superseded` | ← GUI | 通知 `{by: {client, connectedAt}}`。後からつないだ GUI に引き継がれたとき、前の GUI に送ったあと接続を閉じる。GUI は「別の GUI に移りました」と出す |
| `session.ping` | → shj | `{}` → `{}`。生きているかの確認（GUI が 15 秒ごと。ssh が黙って切れたときに気づく） |
| `server.info` | → shj | `{}` → `{shj, serverId, pid, uptime, lastClientAt, idleStopAt, workspaces: n, terminals: n}` |
| `server.shutdown` | → shj | `{force?: bool}` → `{terminals: n}`。ターミナルが動いていると `force` が無い限り `busy` で断る。GUI は確認を出してから送る |

- **バージョンの確認**：`protocol.major` が合わないと `incompatible_protocol`。`protocol.minor` は上がっても互換（足されるだけ）。知らない通知は無視し、知らないメソッドは `-32601`。新しい機能は `capabilities` の文字列で見分ける。
- **shj と GUI の版が違うとき**：GUI は `shj.version` を自分の版と比べる。違えば「古い shj が動いています」と出し、ユーザーが決めたときだけ `server.shutdown` で入れ替える（動いているシェルが消えるため、自動ではやらない）。
- **引き継ぎ**：サーバーが受けつける GUI は常に 1 台。2 台目の `session.hello` が来たら、1 台目に `session.superseded` を送って閉じ、2 台目に引き継ぐ。1 台目が出した返事前の要求は捨てる。閉じ損ねた 1 台目からの要求は `not_owner`。
- **切れる**：標準入出力が閉じたら、GUI がいなくなったとみなす。状態（ワークスペース、ターミナル）は残り、`lastClientAt` を覚える。
- **つなぎ直す**：新しい `session.hello` で `resume: {serverId, rev}` を送る。同じ `serverId` なら状態（ワークスペース、ターミナル）が残っているので、ターミナルは `term.attach` で取り直して続けられる。`serverId` が違えば shj が作り直されたので、GUI はワークスペースの一覧から取り直す。
- **止まる**：`lastClientAt` から 7 日（kisui-terminal の設定の `[server] idle_stop_days`、0 で止まらない）つながらなければ、`kisui serve` は終わる。つながっている間は止まらない。ターミナルでシェルが動いていても止まる（そのシェルは SIGHUP で終わる）。ワークスペースの一覧は、止まる前に保存して次の起動で作り直す（「ワークスペース」の節の「`kisui serve` が止まったあと」）。`[server] idle_stop_days` は kisui-terminal の設定（`~/.config/kisui-terminal/config.toml`）だけで有効。shijimi-editor の `config.toml` にあっても読まない（kisui-terminal#177）。

### 外したメソッド（#557）

次のメソッドは、GUI のファイルの欄と一緒に外した。`kisui serve` は知らないメソッドとして `-32601` を返す。以前の GUI がつなぐと `protocol.major` の食い違い（`incompatible_protocol`）になる。

- 画面：`view.subscribe`・`view.resize`・`screen.get`・`screen.update`・`screen.ack`・`theme.get`・`theme.changed`・`i18n.get`・`i18n.changed`・`blob.get`
- 入力：`input.key`・`input.composition`・`input.mouse`・`input.paste`・`input.focus`・`command.run`・`file.open`
- shj から GUI への通知：`clipboard.write`・`resize.start`・`resize.key`・`resize.reset`・`url.open`（どれも `core` が `Port` で頼んでいたもの）

画面の差分の送り方・入力の変換・ファイルの欄の描き方は、このリポジトリの履歴（#557 より前）に残っている。

### shj から GUI への通知（その他）

| メソッド | 向き | パラメータ |
| --- | --- | --- |
| `pane.show` | ← GUI | `{workspaceId, termId}`。ペインの中のコマンド（`kisui pane split` など）が欄を出した。隠していれば戻し、その欄を active にしてキーを向ける。`workspace.changed` のあとに届く |
| `notify` | ← GUI | `{level, text}`。画面に出さない通知（接続のログなど） |

- サイドバーとの境界は GUI が持つ。`Alt+R`（リサイズモード）は GUI が受けて、`←` `→`（`h` `l`）でサイドバーの境界を動かす（`=` で元の大きさ、`Esc`・`Enter`・`q`・`Alt+R` で終わる）。プライマリの `shj` の中の `Alt+R` も、GUI が先に受ける。

### ターミナル

PTY の出力をそのまま流す。ターミナルは**サーバー全体で持ち**、**ワークスペースごとに、プライマリターミナル 1 つと分割したターミナル 0〜5 個**を持つ。どのワークスペースに属するかは作るときに決まり、cwd からは決まらない（次の節）。

- **プライマリターミナル**：ワークスペースを作ると同時にできる。右の欄の 1 つ目の欄。編集する `shj` はここで動かす。そのシェルの cwd がワークスペースのフォルダを決める。プライマリターミナルは `term.close` で閉じられず、ワークスペースが消えるとき（`workspace.close`）にだけ終わる。
- **分割したターミナル**：足した 2 つ目以降（0〜5 個。合計で 6 個まで）。`term.create` で作り、`term.close` で閉じる。cwd が変わってもワークスペースには何も影響しない。
- 始めるフォルダ：プライマリターミナルは、フォルダ未定のワークスペースならそのマシンの `[server] start_dir`、決まっていればそのフォルダ。分割したターミナルは、ワークスペースのフォルダ（フォルダ未定なら `start_dir`）。

| メソッド | 向き | パラメータ → 結果 |
| --- | --- | --- |
| `term.create` | → shj | `{workspaceId, cols, rows, shell?, env?}` → `{termId, pid, cwd}`。分割したターミナルを足す。ワークスペースのフォルダ（フォルダ未定なら `start_dir`）で始める。そのワークスペースにすでに 6 個あれば `busy`。`shell` が無ければ今の設定どおり。プライマリターミナルは `workspace.create` が作るので、ここでは作らない |
| `term.list` | → shj | `{}` → `{terms: [{termId, pid, cwd, workspaceId, primary: bool, title, cols, rows, alive}]}` |
| `term.attach` | → shj | `{termId, fromSeq?}` → `{seq, replay (base64), cols, rows}`。つなぎ直したとき、溜めておいた出力（1 ターミナルにつき最大 1 MiB のリングバッファ）を取り直す。`fromSeq` より前が捨てられていれば、残っている分だけ返す |
| `term.close` | → shj | `{termId}` → `{}`。シェルに SIGHUP を送る。分割したターミナルだけ（プライマリターミナルに送ると `denied`。ワークスペースごと閉じるときは `workspace.close`） |
| `term.restart` | → shj | `{termId}` → `{pid, cwd}`。終わったプライマリターミナルに新しいシェルを始める（`termId` はそのまま）。プライマリターミナルだけ（分割したターミナルに送ると `denied`）。ワークスペースのフォルダ（フォルダ未定なら `start_dir`）で始める。シェルがまだ動いていれば `busy` |
| `term.resize` | → shj | `{termId, cols, rows}` → `{}` |
| `term.input` | → shj | `{termId, data (base64)}` → `{}`。coneko-term が作ったバイト列をそのまま PTY に書く |
| `term.output` | ← GUI | 通知 `{termId, seq, data (base64)}`。PTY の出力。`seq` はバイト数の累計 |
| `term.ack` | → shj | 通知 `{termId, seq}`。GUI が処理したバイト数。shj は `seq` から 256 KiB より先までは送らない。このとき PTY は読み続けてリングバッファに溜め、溢れた分は捨てる（GUI が止まってもシェルは止めない。捨てた分は `term.attach` で取り直す）（`yes` のような大量の出力で回線と WebView が詰まらないように） |
| `term.exit` | ← GUI | 通知 `{termId, code, signal?}`。シェルが終わった。送り残した `term.output` より先に届くことがある（GUI は `term.exit` のあとも `term.attach` で残りを取る）。溢れて捨てられた分は `term.output` の `seq` が飛んで届くので、欠けは `seq` の連続性で分かる |
| `term.title` | ← GUI | 通知 `{termId, title}` |

- 終わったプライマリターミナルは `alive: false` のまま残り、ワークスペースを消さない（「ワークスペース」の節の 11）。
- JSON では base64 にするので出力が約 1.33 倍になる。MessagePack に変えれば生のバイト列で送れる。「速さが足りなければ MessagePack に」が一番効くのはここ。
- ターミナルの中身を読む `ui/tui/internal/vt` は TUI だけで使う。GUI ではサーバーは PTY のバイト列を中継するだけで、エミュレートしない。コマンドの終了を知らせる印（`command-end`、`shellint`）は、サーバーでは取り出さない。バイト列は coneko-term にそのまま届くので、印が要る機能は GUI の側（coneko-term の `registerOscHandler`）で拾う。サーバーが出力から読むのはタイトル（OSC 0 / 2）だけ。
- GUI の側で決めた細部（`ui/gui/app/src/terminal/link.ts`）：
  - `term.output` の `seq` は、そのかたまりの終わりのバイト数の累計。GUI は書いた分の `seq` を覚え、かたまりの始め（`seq` − 長さ）がそれより先なら欠けとみなして `term.attach`（`fromSeq` は覚えた `seq`）で取り直す。重なる分は捨てる。
  - `term.ack` は coneko-term が書き終えた（`write` のコールバックが来た）ときに返す。画面が遅れると shj が送るのを待つので、大量の出力でも WebView が詰まらない。
  - 取り直した分（最大 1 MiB）は ack の窓の外なので、coneko-term が書き終えるまでは次の `term.attach` を送らず、その間の欠けは書き終えてから 1 回だけ取り直す（coneko-term に積まれる量を「取り直し 1 回分 + ack の窓」までにする）。
  - `term.attach` の返事を待つ間に届いた `term.output` は捨てる（取り直す分に入っている）。キー入力はその間も送る（`yes` を止める Ctrl+C を落とさない）。`term.create` の返事より先に `term.output` が届くことがあるので、作ったら `term.attach`（0 から）で取り直す。
  - 右の欄に出すのは、フォーカスしているワークスペース（無ければ最初につながったマシンの最初のワークスペース）のターミナル。プライマリのシェルが終わったら知らせを出し、Enter で `term.restart` する。画面を外している間や切れている間に終わると `term.exit` が届かないので、付け直し・つなぎ直しのあとに `term.list` で生きているかを確かめ、`term.input`・`term.resize` の `not_found` も終わったものとして扱う。
- GUI の側（ワークスペースの切り替え）：帯を押して `workspace.focus` が受け付けられたら、そのワークスペースのプライマリターミナル（返事の `termId`）に切り替え、溜めた出力を全部取り直して描く（前のシェルは止めない）。どのワークスペースにも必ずプライマリターミナルがあるので、ターミナルを探して作る処理は要らない。切り替えたターミナルの大きさが画面と違えば `term.resize` で合わせる。
- GUI の側（並べ方。`ui/gui/app/src/terminal/group.ts`・`grid.ts`）：右の欄には、フォーカスしているワークスペースのターミナル（プライマリ 1 つと分割したもの。6 個まで）を並べる。プライマリターミナルが 1 つ目の欄。1 個は全体、2 個は左右、3〜4 個は 2×2、5〜6 個は 3×2 で、升目が 1 つ余るとき（3 個・5 個）は最後のターミナルを 2 升ぶんの幅にする。`Ctrl+Shift+T` で `term.create` して足し（6 個なら足さない）キーを向ける。分割したターミナルのシェルが終わったら（`exit`）`term.close` してその欄を閉じ、並び直して隣にキーを向ける。プライマリターミナルのシェルが終わったら、欄を閉じず「Enter で作り直す」を出し、Enter で `term.restart` する。`Ctrl+Shift+矢印` は、キーがターミナルに向いているとき（プライマリ以外の欄を隠していないとき）だけ GUI が受けて隣へ移る。上下は今の欄の左端の列にかかる欄へ移る。今使っている欄は、上端にマシンの色の線を引く（タブの見出しは作らない）。並べたとき（2 つ以上）は、プライマリターミナルの欄の 4 辺にマシンの色の細い枠（1px）も引く（プライマリを使っているときは上端の線と両方）。1 つだけのときは枠を引かない。ワークスペースを移したときは、並べるターミナルがそのワークスペースのものに替わり、今使うのはそのプライマリターミナルになる。
- GUI の側（フォーカスしている欄だけを出す。`Ctrl+Shift+M`）：キーを向けている欄だけを出し、もう一度押すと戻す。隠した欄のターミナルは止めず、戻せば元の状態で出る。

### ワークスペース

**ワークスペースは作業の単位で、フォルダとは 1 対 1 ではない。** 同じフォルダを指すワークスペースが 2 つ以上あってよい。ワークスペースは `workspace.create` で作り、`workspace.close`（GUI の [×]）でしか消えない。フォルダは、プライマリターミナルのシェルの cwd から決まる。

用語：

- **マシン**：サイドバーの見出し 1 つ。「ローカル」と、ユーザーが足した ssh の行き先（総称は「マシン」。「ホスト」とは呼ばない。ローカル以外は「リモート」）。
- **ワークスペース**：作業の単位。サイドバーでは帯 1 本で見せる（「帯」は見た目の呼び名で、仕様ではワークスペースと呼ぶ）。
- **プライマリターミナル**：ワークスペースごとに 1 つのターミナル（「ターミナル」の節）。
- **分割したターミナル**：足した 2 つ目以降のターミナル（0〜5 個）。

決めたこと（番号は #445 で決めた順）：

1. **フォルダと 1 対 1 ではない**。同じフォルダを指すワークスペースが 2 つ以上あってよい。`workspaceId` はフォルダのパスから作らず、shj が作るときに振る不透明な文字列（保存して次の起動でも同じ値を使う）。
2. **[+] で作る**：マシンの見出しの [+] を押すと、フォルダ未定のワークスペースがすぐできる（`workspace.create`）。プライマリターミナルは、そのマシンの kisui-terminal の設定（`~/.config/kisui-terminal/config.toml`）の `[server] start_dir` で始まる（書いていなければ `~`。書いたフォルダが無ければ設定ファイルの間違い。17 と同じ扱い）。キーはプライマリターミナルに向く。フォルダ未定のあいだ、サイドバーには「（フォルダ未定）」と出し、ファイルツリーは空。フォルダを選ぶ窓は作らない（`cd` や zoxide の `z` で移ればよい）。
3. **フォルダはプライマリターミナルの cwd だけから決める**。決め方は下の「フォルダの決め方」。同じフォルダの中での `cd`（`cd src` など）では何も起きない。
4. **`cd` はプロジェクトの切り替え**：プライマリターミナルが別のフォルダへ `cd` したら、そのワークスペースのフォルダがそこに切り替わる（新しいワークスペースは増えない。`workspace.changed` の `updated` で `folder` が変わる）。
   - 行き先のフォルダを指すワークスペースがすでにあっても、まとめない（同じフォルダのワークスペースが 2 つになる）。
   - 分割したターミナルはそのまま残す（元のフォルダにいたまま、そのワークスペースに属する。勝手に止めない、`cd` を打ち込まない）。
5. **`cd ~` と `cd /`（ホームと `/` そのもの）では切り替えない**。開いているファイルも閉じない。次にプロジェクトのフォルダへ移ったときに切り替わる。
6. **分割したターミナルの `cd` は、ワークスペースに何も影響しない**。
7. **[×] で閉じる**（`workspace.close`）：そのワークスペースのターミナル（プライマリと分割）を全部終わらせる。プログラムが動いているターミナルがあれば `busy` で断り、GUI は「動いているプログラムを終わらせますか」と確認を出してから `force: true` で送り直す。ワークスペースは [×] でしか消えない（シェルがいなくなっても消えない）。
8. （#557 で要らなくなった）同じファイルを複数のワークスペースで開いたときのバッファの共有は、`kisui serve` が `core` を持たなくなったので無い。別々の `shj` が同じファイルを開いたときは、ファイルの変更を検知して読み直す TUI の仕組みに任せる。
9. **`kisui serve` が止まったあと**（7 日の idle 停止・`server.shutdown`）：ワークスペースの一覧（`workspaceId` とそれぞれのフォルダ。フォルダ未定も）をそのマシンのファイルに保存しておき、次に起動したときに作り直す。プライマリターミナルはそのフォルダ（フォルダ未定なら `start_dir`）で自動で作り直す。保存していたフォルダがもう無ければ、フォルダ未定として作り直し、プライマリターミナルは `start_dir` で始める（ワークスペースは消さない）。分割したターミナルは戻さない。保存先は `$XDG_STATE_HOME/shijimi-editor/workspaces.json`（`serve.log` と同じ場所。nightly は別。実装は #450）。
10. **ターミナルの形**（「ターミナル」の節）：ワークスペースごとに、プライマリターミナル 1 つと分割したターミナル 0〜5 個。右の欄に並べるのは、フォーカスしているワークスペースのターミナル。
11. **プライマリターミナルで `exit` しても、欄を閉じない**。「Enter で作り直す」を出し、Enter でワークスペースのフォルダ（フォルダ未定なら `start_dir`）で新しいシェルを始める（`term.restart`）。分割したターミナルの `exit` は、欄を閉じて並び直す。
12. **リモートを足す**：サイドバーの一番下は「+ リモートを足す」（herdr の `machine add` のような形）。カードの窓で ssh の行き先（`~/.ssh/config` の候補）と名前（空なら ssh の行き先）を入れる。足すときに ssh でつなぎ（「ssh 越しに shj を起動する」）、`shj` が無ければ確認してから送り、`kisui serve` を起動できたらマシンを保存して見出しを出す。つなげなければ理由を出して保存しない（実装は #451）。マシンの一覧は GUI の側（手元）が持つ。shj のプロトコルには出ない。
13. **サイドバーに出るマシン**は「ローカル」と足したマシンだけ。`~/.ssh/config` のホストを全部並べない（候補に出すだけ）。
14. **マシンの見出しを右クリック**して「名前を変える」「外す」。外しても、そのマシンの `kisui serve` は止めない。
15. **既定のマシン**：手元（GUI を動かしているマシン）の kisui-terminal の設定（`~/.config/kisui-terminal/config.toml`）に書ける。設定ファイルに書いたマシンは、GUI の「外す」「名前を変える」では変えられない（設定ファイルを直す。実装は #453）。

    ```toml
    [[gui.machines]]
    ssh = "dev-vm"     # ssh の行き先
    name = "dev"       # サイドバーに出す名前。省くと ssh の行き先
    ```

16. **総称は「マシン」**（「ホスト」ではない）。「ローカル」もマシンの 1 つで、ほかは必ずリモート。足すボタンと窓は「リモートを足す」（#530）。
17. **設定ファイルに間違いがあれば起動しない**：TOML の書き方、知らない項目、型の違いが 1 つでもあれば、エディタも GUI も起動せず、ファイルの場所・行・理由を出す（実装は #446）。`start_dir` のフォルダが無い、`on-switch` が無い、も間違いに入る。
18. **名前の無いファイルは作れない**：TUI と GUI の `:new`（`:n`）は名前が必須（例：`:new foo.go`。実装は #447）。

フォルダの決め方（shj が行う。プライマリターミナルだけが対象）：

1. プライマリターミナルのシェルのプロセスの cwd を OS から読む（Linux は `/proc/<pid>/cwd`、macOS は `proc_pidinfo` の `PROC_PIDVNODEPATHINFO`）。フォアグラウンドのジョブの cwd ではなく、シェルの pid の cwd を使う。
2. cwd から親へたどり、最初に `.git`（フォルダでもファイルでもよい。git worktree は `.git` ファイル）か `.shijimi-editor/` があるフォルダをフォルダにする（`kind` は `git` / `shijimi`）。
3. 目印が無ければ cwd そのものをフォルダにする（`kind: "cwd"`）。
4. ただし cwd が `~` か `/` そのものなら、切り替えない（5）。たどる途中で `~` や `/` に着いても、そこはフォルダにしない。
5. 読むのは 1 秒に 1 回。フォルダが変わったときだけ通知する。（OSC 7 などシェルからの通知を足すのは、1 秒の遅れが気になってからにする）

`kisui serve` は `core` を持たない。フォルダが切り替わっても、`kisui serve` は一覧のフォルダを書き換えるだけで、編集中のファイルには触らない（編集はプライマリの欄の中の `shj` が行う）。

| メソッド | 向き | パラメータ → 結果 |
| --- | --- | --- |
| `workspace.list` | → shj | `{}` → `{workspaces: [Workspace], focus}`。`Workspace` は `{id, folder: path\|null, kind: "git"\|"shijimi"\|"cwd"\|null, name: string\|null, branch?, primary: termId, terms: [termId]}`。`folder` が `null`（`kind` も `null`）なのはフォルダ未定のあいだ。`name` はフォルダ未定なら `null`（GUI は「（フォルダ未定）」と出す）。`primary` はプライマリターミナル、`terms` は分割したターミナル（並べる順）。`extras` は下の「ターミナルでない欄」の `[{id, kind, path, mime, size, url?}]`（無ければ `[]`。並びは開いた順で、GUI はターミナルの後ろに並べる）。以前あった `files`（開いているファイル）は #557 で外した |
| `workspace.create` | → shj | `{}` → `{id, termId}`。フォルダ未定のワークスペースを作り、プライマリターミナルを `start_dir` で始める。`termId` はそのプライマリターミナル。作ったワークスペースにはフォーカスしない（GUI が `workspace.focus` を送る） |
| `workspace.close` | → shj | `{id, force?: bool}` → `{}`。ターミナル（プライマリと分割）を全部終わらせてワークスペースを消す。プログラムが動いているターミナルがあれば、`force` が無い限り `busy` で断る（何も閉じない。GUI は確認を出してから `force: true` で送り直す）。`busy` の `data` は `{reason: "running"}` |
| `workspace.changed` | ← GUI | 通知 `{added?: [Workspace], removed?: [id], updated?: [Workspace]}`。ワークスペースが増えた / 減った / 中身（`folder`、ターミナルの増減、ブランチ）が変わった。`workspace.create`・`workspace.close` を送った GUI にも届く（返事より先に来ることがある） |
| `workspace.focus` | → shj | `{id}` → `{rev, termId}`。フォーカスを移す（GUI のフォーカスは 1 つで、`workspace.list` の `focus` で分かる）。`termId` はそのワークスペースのプライマリターミナル |

- `rev` はサーバー全体で 1 つの数にする（ワークスペースを移しても増え続ける）。
- **前の設計から消すもの**：`term.cwd`（フォルダが変わったことは `workspace.changed` の `folder` で分かる。分割したターミナルの cwd は GUI は要らない）と `workspace.close_files`（ワークスペースは [×] でしか消えず、ファイルだけ閉じる操作は作らない）。`workspaceId` を `null` にして「ワークスペースに属さない」を表すこともしない（どのターミナルもどれかのワークスペースに属する）。
- 空きの扱い：ワークスペースが 1 つも無いとき、GUI は何も出さずに [+] を待つ。ワークスペースを自動では作らない。

#### ターミナルの中の shj

GUI のターミナルの中で動く TUI の `shj` は、GUI の外と同じに動く。自分のファイルツリーと変更の一覧を出し、内蔵ターミナルを使う。`kisui serve` に名乗ることは無い。

- `kisui serve` が渡す環境変数と、`serve-primary.rpc` の決まりは [kisui-shj-protocol.md](kisui-shj-protocol.md) と、リポジトリの根の [docs/protocol.md](../../../../docs/protocol.md)。
- **コマンドの届き先（#554）**：`shj diff`・`shj open` などは、`SHIJIMI_GUI_WORKSPACE` があって、そのワークスペースのエディタのリンク（`<ソケットのディレクトリ>/gui-<workspaceId>/primary.sock`。`ctl.GUILinkPath`）が生きていれば、そのエディタに届く。無ければ、GUI の外と同じ探し方をする（`ctlclient.FindSocket`）。
- shj の画面を GUI の部品で描き、GUI のサイドバーにファイルツリーと変更の一覧を出すのは、エディタの App（[gui-screen.md](gui-screen.md)）。

### ssh 越しに kisui を起動する

GUI はシステムの `ssh` を子プロセスとして起動する（`~/.ssh/config` と ssh-agent をそのまま使うため）。ssh がパスワードや 2 段階認証を求めるときは `SSH_ASKPASS` で GUI の窓に出す。

1. **kisui の場所**：`~/.cache/kisui-terminal/<GUI の版>/kisui` だけ。リモートの PATH の `kisui` は使わない（GUI と同じ版しか使わないため。`SHIJIMI_REMOTE_KISUI` で場所を手で指定したときを除く）。無ければ、ユーザーに聞いてから GUI が転送する。PATH の `kisui` には触らない。リモートの OS とアーキテクチャは `uname -sm` で調べ、合う実行ファイルを GitHub Releases から GUI が取って送る。取ったら送る前に、GitHub Releases の checksums（GUI の Release に上げる `SHA256SUMS`。`sha256sum` の形式）にある SHA-256 と、取得した実行ファイルを比べる（取得の段階の確認。合わなければ ssh を起動する前に捨てる）。リモートに置いたファイルも同じ値かを確かめる（転送の壊れの確認。リモートで一時ファイルの SHA-256 を計り、合ったときだけ `kisui` の名前にする）。kisui が無いことは、2 のコマンドの終了コード 97 で知る（`ssh` 自身の失敗は 255）。取り先は shj のリリースではなく GUI の Release（#581）で、普通の版はタグ `kisui-terminal-v<GUI の版>` の `kisui-<os>-<cpu>`、nightly 版の GUI は動くタグ `kisui-terminal-nightly` の `kisui-nightly-<os>-<cpu>` を取る。
2. **つなぐ**：`ssh -T host -- sh -c '<1 の場所に kisui があれば exec <kisui> attach、無ければ exit 97>'`（ログインシェルが fish などでも動くよう `sh -c` で包む。環境変数 `SHIJIMI_REMOTE_KISUI` で場所を指定したときは、その場所だけを見て `command -v <kisui> >/dev/null 2>&1 || exit 97; <kisui> attach`）（`-T` は端末を割り当てない）。ユーザーの `ssh_config`（`ControlMaster` など）はそのまま効く。
3. **`kisui attach` がすること**（リモートで動く橋渡し）：
   1. 標準出力に `@@shj-rpc 1@@` を出す。
   2. ソケットのフォルダを見て、`kisui serve` が動いていれば、その Unix ソケットにつなぐ。**すでに動いている shj につなぎ直す方法はこれ。** ssh のたびに新しい shj は起動しない。
   3. 動いていなければ、`kisui serve` を切り離して起動する（`setsid`。標準入出力は閉じ、ログはファイルへ）。ソケットができるまで（最大 5 秒）待ってつなぐ。2 台の GUI が同時に起動しても 1 つになるよう、ソケットのフォルダの中のロックファイル（`flock`）を使う。
   4. 標準入出力とソケットの間を、バイトのままコピーする（プロトコルは解釈しない）。どちらかが閉じたら終わる。
4. **「ローカル」**：`ssh` を挟まず、GUI が、自分と一緒に配った `kisui`（AppImage の `usr/bin/kisui`、.app の `Contents/MacOS/kisui`、Nix のパッケージの `../libexec/kisui`。環境変数 `SHIJIMI_KISUI` があればそれを使う）の `kisui attach` を直接起動する。PATH の `kisui` や `shj` は探さない（GUI と同じ版しか使わない）。Finder や Dock から起動した macOS のアプリはログインシェルの PATH を引き継がないので、起動のときにログインシェル（`$SHELL -l -i -c`、5 秒で諦める）に PATH を聞き、GUI の PATH とよく使う場所（`~/.nix-profile/bin`・`/opt/homebrew/bin`・`/usr/local/bin`・`~/.local/bin` など）を足して、`kisui attach` に渡す（`kisui serve` の中のターミナルが `shj` などを見つけるため）。待つのはメインスレッドの外（`connect` は async のコマンド）。`kisui attach` にもこの PATH を渡す（`kisui serve` の中のターミナルが引き継ぐ）。
4b. **欄の中の `shj`**：kisui は、欄のターミナル（`term.create`・プライマリの再起動を含む）を始めるとき、同梱の shj のあるフォルダを `PATH` の先頭に足す。フォルダは、環境変数 `KISUI_SHJ_DIR`（Nix のパッケージで GUI が渡す。`../libexec/shj-bin`）、無ければ kisui の実行ファイルと同じフォルダ（AppImage の `usr/bin`、.app の `Contents/MacOS`、リモートのキャッシュ `~/.cache/kisui-terminal/<GUI の版>/`）の `shj`。リモートでは、1 の転送で kisui の前に同じ Release の `shj-<os>-<cpu>`（nightly は `shj-nightly-<os>-<cpu>`）も同じ確かめ方で入れる。Nix の GUI は shj を `bin/` に出さない。
5. **版が違う shj が動いていたら**：`session.hello` の結果で GUI が気づく（前の節）。`attach` は版が違っても動いているサーバーにつなぐ（勝手に入れ替えない）。

セキュリティ：Unix ソケットは 0700 のフォルダの中（自分のユーザーだけ）。`kisui serve` はネットワークに待ち受けない。リモートの認証は ssh に任せる。`kisui attach` の段階で追加の認証はしない（同じユーザーなら元々シェルを開ける）。

### サーバーモード（`kisui serve`）の中身

- `kisui serve` は `core` を持たない。持つのは、ワークスペース・ターミナル・ファイルツリー（`tree.*`・`git.*`）・プライマリの `shj` との連携（`serve-primary.rpc`）だけ。
- 制御用ソケット（`ctl`）と Claude Code 連携（`ide`）は持たない。`shj diff`・`shj exec` は、プライマリの `shj` のソケットへ届く（「プライマリの shj」の節）。言語サーバーと整形も `kisui serve` では起動しない（direnv の環境を読む処理は、編集が `kisui serve` の外に出たので要らなくなり、外した）。
- `core.Port` は `kisui serve` が満たさない。クリップボードへの書き込み（OSC 52）と URL を開く操作は、プライマリの `shj` の端末が GUI の coneko-term に送る。
- ログは `$XDG_STATE_HOME/shijimi-editor/serve.log`（無ければ `~/.local/state/…`）。サイズが 10 MiB を超えたら先頭を捨てる。

### GUI の配り方と自動更新

- リリースの workflow（`.github/workflows/gui-release.yml`。`release.yml` と `nightly.yml` から呼ぶ）が、Linux の AppImage（x86_64・aarch64）と macOS の署名なしの `.dmg`（universal）を作り、Tauri の updater の `latest.json` と一緒に Release に上げる。
- 自動更新は AppImage と `.dmg` だけ（cargo の feature `updater`。workflow だけが付ける）。Nix で作る版（`nix build .#kisui-terminal`・home-manager の `programs.shijimi-editor.kisui-terminal`）は付けないので、更新は `nix flake update` と `home-manager switch` で行う。
- 更新は、起動のときに 1 度だけ調べ、新しい版があれば右下に出し、ユーザーが「更新して再起動」を押したときだけ入れ替える（編集中に勝手に起動し直さない）。調べられなかったときは何も出さない。
- 普通の版は `releases/download/kisui-terminal-latest/latest.json`（GUI のリリースのたびに置き換える pre-release `kisui-terminal-latest` のもの。shj のリリースは指さない）、nightly 版は pre-release `kisui-terminal-nightly` の `latest.json` を見る。nightly 版は `tauri.nightly.conf.json` を重ね、名前 `kisui-terminal-nightly` と identifier を変えて普通の版と並べて入れられるようにする。nightly は版の前後を問わず、`latest.json` の版が今と違えば更新とする（`allowDowngrades`）。
- GUI の版は shj の版とは別で、`ui/gui/app/src-tauri/Cargo.toml` の `version`（workflow は `tauri build --config`、Nix は `TAURI_CONFIG` で入れる）。リモートに入れる shj の版（上の「ssh 越しに shj を起動する」の 1）もこれを使う。
- 署名鍵は minisign で、パスワードは付けない（秘密鍵は 1Password にしか置かないので、足しても守りは強くならない）。workflow は 1Password のサービスアカウントで、ビルドの直前に読む。公開鍵は `tauri.conf.json` の `plugins.updater.pubkey`。

## 3. あとから足せる余地

- **新しいメソッド**は `capabilities` で見分ける。メソッドの意味を変えるときは `protocol.major` を上げる。ワークスペースをフォルダから切り離す変更（「ワークスペース」の節）は `workspace.*`・`term.*` の意味と形を変えるので、`protocol.major` を 1 つ上げる（実装は #448）。文言を `Msg` で送る変更（`screen.update` の文言が文字列から `{key, args}` になる）も形が変わるので、`protocol.major` を 3 に上げた（実装は #466）。画面と入力のメソッドを外した変更（#557）で 4 に上げた。

## 4. 決めたことと理由

- **ターミナルの出力は変換せずに流す**：`ui/tui/internal/vt` を GUI に持ち込まず、coneko-term の機能をそのまま使える。
- **GUI の編集画面を外し、編集はプライマリの欄の中の `shj` に任せる（#557）**：TUI と GUI で同じ画面を 2 回作り続けないため。GUI がファイルの欄で `Screen` を描き、キー・IME・マウス・貼り付けを作り直す方式は、TUI に機能が増えるたびに GUI も直す必要があり、揃え続けられなかった。GUI はマシン・ワークスペース・ターミナルの欄・ファイルツリー（マルチプレクサ）に絞り、GUI にしかできないもの（動画・ブラウザ）だけを欄として足す。外すと、`kisui serve` が持っていた編集の部品（ワークスペースごとの `core`、画面と入力のメソッド、制御用ソケット、Claude Code 連携、言語サーバーと整形の起動、未保存の編集の `.bk`）も要らなくなる。
- **`protocol.major` を 4 に上げる（#557）**：`view.*`・`screen.*`・`input.*` などを外し、`Workspace.files` を消すため。古い GUI は `incompatible_protocol` になり、GUI が新しい `shj` を入れる流れに乗る（動かない画面を出さない）。
- **`Cmd+J`・``Ctrl+Shift+` `` を外す（#557）**：IDE モードとターミナルモードの切り替えが無くなったので、押すものが無い。右の欄は全部ターミナル（自動で並べる）で、隠す・出すは `Ctrl+Shift+M`（Mac は `Cmd+Shift+Enter`）。
- **`Alt+R` は GUI が受けてサイドバーの境界だけを動かす（#557）**：以前は `core` がリサイズモードに入り、GUI に `resize.start` を送っていた。`core` が無いので GUI が直接入る。動かせる境界は、サイドバーとその右のターミナルの間だけになった（ファイルの欄とターミナルの境界、差分とプレビューの分割は無くなった）。
- **`[editor.auto-save] on-switch` を必須にしない（#557）**：`kisui serve` が開いているファイルをどうするかを決めるためだけの設定だった。自動保存を切っても書かなくてよくなり、書いてある設定ファイルが読めなくなるのは避けたいので、値の検査はそのまま残して使わない。
- **ツリーは、`shj` のツリーと別の API にする**：GUI は複数のワークスペースのツリーを同時に持ち、開閉は GUI の状態だから。
- **`kisui attach` と `kisui serve` を分ける**：ssh が切れても状態を残し、つなぎ直しを同じ流れ（`attach` を再実行）にするため。
- **framing は改行区切りの JSON**：ssh の標準入出力に載せやすく、ACP・制御用ソケットと同じ。MessagePack にするときは長さ付きにする。
- **版が違う shj を勝手に入れ替えない**：動いているシェルが消えるため。
- **ワークスペースの消え方**：[×]（`workspace.close`）でしか消えない。シェルがいなくなっても、ファイルが無くなっても消えない。理由：`cd` はプロジェクトの切り替えで、フォルダが変わるのはワークスペースが替わるのではなく同じ作業の場所が移るだけ。前の設計（シェルもファイルも無くなったら消える）は、`cd ~` や `exit` で、並べたワークスペースが勝手に消えてサイドバーの並びが動いた。ユーザーが作ったものは、ユーザーが閉じるまで残す。
- **ワークスペースをフォルダから切り離す**（`workspaceId` をパスから作らない）：同じプロジェクトにワークスペースを 2 つ並べたい（別のブランチの作業、別のターミナルの使い方）。フォルダが ID だと 1 つにしかできず、`cd` のたびに ID が変わって帯が消えて増える。
- **フォルダはプライマリターミナルの cwd だけから決める**：どのターミナルの cwd からでも決めると、分割したターミナルで `cd` するたびにワークスペースが動き、`git log` を見に別のフォルダへ寄っただけで開いているファイルが閉じる。プライマリの欄のシェルを指すので、ユーザーに分かりやすい。
- **`cd ~`・`cd /` で切り替えない**：プロジェクトの外へ出ただけでファイルを閉じない。次にプロジェクトに入ったときに切り替わる。
- **`cd` でまとめない**：行き先のフォルダにワークスペースがあっても、勝手に 1 つにしない（ワークスペースは [×] でしか消えず、1 対 1 でもないため。2 つに見えるのは、ユーザーが作ったとおり）。
- **プライマリターミナルと分割したターミナル**：どのワークスペースにも、フォルダを決める 1 つのシェルが必ずある（フォルダ未定でも）。プライマリターミナルの `exit` で欄を閉じないのは、閉じるとフォルダを決めるシェルがいなくなり、右の欄の 1 つ目が空になるため。
- **`protocol.major` を上げる**：`workspaceId` の作り方、`term.create` の形、`workspace.list` の形が変わり、古い GUI は正しく動かないため。
- **`workspace.close_files`・`term.cwd` は消す**：前者は「帯だけ残してファイルを閉じる」ためのもので、ワークスペースが勝手に消えなくなったので要らない。後者は、どのターミナルの cwd でもワークスペースが決まった前の設計のためのもの。
- **マシンの一覧は GUI が持つ**：`kisui serve` はマシンの一覧を知らない（自分のマシンのことしか知らない）。「ローカル」の shj も、足した ssh の先の shj も、同じプロトコルで同じように話す。
- **設定ファイルの間違いで起動しない**：知らない項目を黙って捨てると、`start_dir` のつづりを間違えたときに `~` で始まり、原因が分からない。
- **名前の無いファイルを作らない**：ワークスペースがフォルダ未定にもなるので、名前の無いファイルの保存先が決まらない。
- **core と UI の境目は UI の違いを知らない形にする**：core が TUI 専用の機能（ターミナルのパネル、マルチプレクサ、境目のドラッグ、OSC 52、レイアウトの状態）を持つと、別の UI がそれを空の実装で埋めることになり、core が UI の違いを知ってしまう。UI が増えたり変わったりするたびに core を直すことにもなる。そのため core は Port（「1. 中身と TUI の描画の境目」の「core が知る相手は Port だけ」）だけを知り、TUI 専用のものは tui に出す。Port のメソッドは、どの UI でも同じ意味で、戻り値を待たない形に限る。
