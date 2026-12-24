# GUI 版の設計：GUI と shj のプロトコル、`internal/ui` の切り離し方

Issue #270 の設計書（親は #271）。決めるのは次の 2 つ。

1. GUI と shj の間のプロトコル（JSON-RPC）。
2. `internal/ui` を「中身」と「TUI の描画」に分ける方法と順番。

この文書は設計だけで、コードは変えない。実装は末尾の一覧を Issue にして進める。画面のデザインは扱わない（ユーザーと決めたモックを使う）。

**2026-11-06 の方針変更（#549〜#557）**：GUI はターミナルマルチプレクサ（マシン・ワークスペース・ターミナルのペイン・ファイルツリー）を受け持ち、編集は GUI のターミナルのペインの中で TUI の `shj` を動かして行う。TUI と GUI の機能を揃える方式はやめた。#557 で、GUI のファイルのペイン（編集画面）と、それを支えた `kisui serve` の中の編集の部品（ワークスペースごとの `core`、画面と入力のプロトコル、制御用ソケットと Claude Code 連携、言語サーバーと整形の起動）を外した。プロトコルの `major` は 4。この文書の画面（`Screen`）を GUI へ送る話は、外したものを「（#557 で外した）」と書いて残し、今もある部分と区別する。

## 方針（決まっていること）

- GUI の殻は Tauri。画面は Web（WebView）。対応 OS は Linux と macOS。
- 中身の shj は Go のまま。将来 GPU で描くネイティブの画面にするときは、画面を描く部分だけを Rust で作り、shj とはこのプロトコルでつなぐ。だからプロトコルは Web にもネイティブにも使える形にする（ブラウザの API や DOM を前提にしない）。
- 編集は GUI のターミナルのペインの中で動く TUI の `shj` がする。GUI は編集画面を持たず、キーやマウスを `kisui serve` に送って編集させることもしない。Helix 風のキー操作を GUI で作り直さない（#557）。
- GUI にしかできないもの（動画など）だけを、あとから GUI のペインとして足す。
- 「ローカル」の shj も、リモートと同じプロトコルで話す。
- TUI は中身（`core`）と同じプロセスで動く。TUI は core の関数を直接呼び、core からの呼び出し（Port）も直接受ける。`kisui serve` は `core` を持たない（以前は、同じ境目を JSON-RPC に直すアダプターとして `core` をワークスペースごとに持っていた。#557 で外した）。
- ターミナルは「画面に何を出すか」に変換しない。PTY の出力をそのまま GUI（coneko-term）に流し、入力もそのまま PTY に流す。
- GUI を閉じても、リモートの shj とシェルは動き続ける。7 日間（`config.toml` で変更可）どの GUI からもつながらなければ、shj は自分で止まる。
- 2 台の GUI が同じ shj につないだら、あとからつないだほうに引き継ぐ。

## 全体像

```
手元                                      各マシン（「ローカル」も同じ）
┌────────────────────┐                   ┌───────────────────────────────────────┐
│ GUI (Tauri + Web)  │  ssh の標準入出力    │ kisui attach ──┐ （ssh が切れたら終わる） │
│  ・サイドバー        │ ◀─── JSON-RPC ───▶ │              ▼ Unix ソケット          │
│  ・ターミナルのペイン    │                   │ kisui serve （ssh から切り離して動く）   │
│  ・coneko-term    │                   │  ├ ワークスペース（フォルダ・ターミナル）│
└────────────────────┘                   │  ├ ターミナル管理（PTY・cwd の監視）    │
                                          │  ├ ツリー・git                        │
                                          │  └ ペインの shj との連携               │
                                          └───────────────────────────────────────┘
                                                  ▲ serve-primary.rpc
ターミナルのペインの中:      shj  =  core + TUI の描画  （同じプロセス、関数を直接呼ぶ）
```

- `kisui serve`：画面を持たない（headless）常駐プロセス。編集はせず、ワークスペース・ターミナル・ファイルツリー・ペインの `shj` との連携だけを持つ。ユーザーごと・チャンネルごと（nightly は別）に 1 つ。
- `kisui attach`：ssh の先で動く小さな橋渡し。標準入出力と `kisui serve` の Unix ソケットをつなぐ。ssh が切れると終わるが、`kisui serve` は残る。
- ソケットの置き場所は今の制御用ソケットと同じ作り（`$XDG_RUNTIME_DIR/shijimi-<uid>/`、0700。nightly は `shijimi-nightly-<uid>`）。`XDG_RUNTIME_DIR` が無いときは一時フォルダの下で、そこはほかのユーザーも書けることがある。だから `kisui serve` と `kisui attach` は使う前に、ペインの中のコマンド（`kisui open` など）はつなぐ前に、置き場が「シンボリックリンクでないディレクトリ・持ち主が自分・権限が 0700」であることを確かめる（`ctl.CheckSocketDir`）。合わなければ、理由を出して使わない（持ち主も権限も直さない）。無ければ 0700 で作ってから同じに確かめる。

## 1. 中身と TUI の描画の境目

この章は `core` を TUI の描画から切り出したときの設計で、今も TUI の構造として生きている。GUI が `Screen` を受け取る部分（`kisui serve` の中のアダプター、GUI の描画）は #557 で外したので、GUI に触れた文は当時の設計の記録として読む。`core/screen` は TUI が描くためのデータとして残る。

### 3 つに分ける

| 部品 | 持つもの | 依存してよいもの |
| --- | --- | --- |
| 中身（`core`） | 編集・補完・LSP・差分・検索・エージェントなどの状態。入力を受け取り、「画面に何を出すか」（`Screen`）を作る | `buffer`・`lsp`・`config` など。bubbletea・lipgloss・端末のマス目の幅は使わない |
| TUI の描画 | `Screen` を文字のマス目にして描く。端末の大きさ、ペインの幅、端末の機能（キーを離した通知、カーソルの位置）を持つ | `core`、bubbletea |
| GUI の描画（#557 で外した） | プロトコルで受け取った `Screen` を描く | プロトコルだけ（Tauri の Web 画面） |

`core/screen`（`Screen` のデータ型だけ。外に依存しない）を作る。`core` が作り、TUI の描画とプロトコルが読む。

### core が知る相手は Port だけ

境目は UI の種類によらない形にする。core は 1 つのインターフェース（以下 Port）だけを知り、TUI がそれを満たす（GUI 用のアダプターが `kisui serve` の中にあったが、#557 で外した）。UI から core へは `Input` と `core.Screen()`、core から UI へは Port の呼び出しで、どちらも相手が TUI か GUI かで形が変わらない。

Port のメソッドの条件は 2 つ。

1. **どの UI でも同じ意味になる**。「通知を出す」「終了する」「クリップボードに書く」のように、UI の違いに左右されない言い方にする。「ターミナルのパネルを開く」「境目をドラッグする」のように、特定の UI の部品を前提にした言い方は入れない。
2. **戻り値を待たない**。core は呼んだら先へ進む。答えが要るときは、UI が後から `Input` で core に返す。GUI へ運ぶときに JSON-RPC の往復を待たずに済み、TUI と GUI で core の動きが変わらない。

運び方だけが違う。

| | core を呼ぶ | core からの呼び出しを受ける |
| --- | --- | --- |
| TUI | core の関数を直接呼ぶ（同じプロセス） | Port を満たす TUI が直接受ける |
| GUI | アダプターが JSON-RPC（`input.*` など）を受けて core の関数を呼ぶ | アダプターが Port を満たし、呼び出しを JSON-RPC の通知に直して GUI へ送る |

TUI 専用のものは core に置かず、`ui/tui` に出す。`ui/tui/vt` のターミナルのパネル、マルチプレクサのペイン、OSC 52、境目のドラッグ、レイアウトの状態がそうである。P12 のエクスプローラ・CHANGES・エージェントのパネルも、TUI はツリーと git のデータから自分で描く（GUI がツリーの API から描くのと同じ）。端末の画像（Kitty のグラフィックス）も TUI の都合で、core は `ui/tui/kitty` を知らない（画像の大きさの上限は TUI が `core.MaxImageCells` に入れ、画像を端末へ送る・消すのは TUI が Port の `ImageClosed` を受けて行う）。

単体編集モード（`single`）は core のモードのままにする。1 ファイルを閉じたときの終了は、core から UI への呼び出し（例 `Exit()`）にし、TUI はプロセスを終え、GUI のアダプターは通知に直す。

Port は `core/port.go` の `core.Port` で、`WriteClipboard`・`OpenURL`・`Exit` と、レイアウトの `ShowSide`・`ShowTerm`・`ShowAgent`・`DragBorder`・`StartResize`・`ResizeKey`・`ResetPanes`、ターミナルのパネルの `TermFocus`・`TermToggle`・`TermKey`・`TermRun`・`TermPaste`・`TermClose`、マルチプレクサのペインで終わったコマンドの `CommandEnded`、画像を見せなくなったことの `ImageClosed`、テーマの色の反映の `SetPalette`、文言を訳してもらう `Text` と、設定を読んだことを伝えて UI 自身の設定（表示言語など）を取らせる `ConfigRead` を持つ。ターミナルのパネル（`ui/tui/vt`）とマルチプレクサ（herdr・tmux・zellij・cmux）のペインは tui だけが持ち、core は意味（走らせたい行、貼り付けたい文字）だけを Port で伝える（ペインのときは `core.Layout` の `TermInPane` が立ち、core はパネルの表示とフォーカスを持たずに `TermToggle`・`ShowTerm`・`TermRun`・`TermPaste` だけを呼ぶ）。tui はシェルが見せた失敗を `core.AddFailureTab`・`ClearFailure`・`KeepFailuresOf` で core へ返す。表示中かどうかは UI が `core.Layout` の入力で返す。TUI（`tui.App`）が満たし、`core.Host` は無い。`OpenURL` の結果は `core.OpenURLResult` の Event で返る。マウスは `Input`（`core.Mouse`）の形で TUI が扱う（`tui.App.HandleMouse`。画面のマス目の当たり判定のポップアップ・境目・ターミナルを済ませて、core の関数を呼ぶ）。ホバーの下の単語は core が決め（`Core.HoverCellWord`）、ホバーのスクロール（`Core.ScrollHover`）の上限だけは、ポップアップの大きさを知る UI が合わせる。レビューのコメントの入力欄は core の `core.TextArea` で、編集と折り返しは core が行い、UI は `Rows`・`CursorCell` を描く。キーの離しの通知は `core.ReleasesReported` の Input で core が受けて覚え、テーマの色の反映は Port の `SetPalette` で UI に頼む。`core.New`・`NewIn`・`NewSingle` は Port を受け取る。core が UI を知るのは Port だけで、`core.FrontEnd` と `headless` は無い。

### 「画面に何を出すか」（`Screen`）のデータの形

要点は次の 5 つ。

1. **意味で伝える。** 色は RGB ではなく「テーマ上の名前」（`syntax.keyword`、`diag.error`、`selection` など）で伝える。名前と色の対応表（テーマ）は別に送る（`theme.get`）。TUI の描画は同じ名前を lipgloss のスタイルにする。
2. **マス目に変換しない。** 行は「文字列 + スタイルの区間」で表す。文字の幅の計算と、字下げの線の引き方は描く側の仕事（ただしマウスの位置のマス目 → rune の位置の変換だけは `core` が行う。「入力」の節）。ただし見える行数と桁数は GUI が送り（`view.resize`）、スクロールや折り返しは shj が決める。等幅フォントで描く前提。
3. **領域（region）ごとに分ける。** TUI は全部を並べて描き、GUI は必要な領域だけ受け取る（左の一覧と右下のターミナルは GUI が自前で作るので、`Screen` の購読に入れない）。
4. **位置は「ペインの中の行と桁」。** 画面全体の座標を持たない。マウスの位置も同じ形で送る。
5. **文言はキーと値（`msg.Msg`）。** `core` と `screen.Screen` は文言を訳さず、i18n のキーと埋める値（`core/msg`）で持つ。訳すのは UI で、TUI は描くとき、GUI は受け取ったあとに訳す。`kisui serve` は `Msg` を訳さずに送り、翻訳の表は `i18n.get` で渡す（「画面の送り方」の表）。`Msg` の JSON は、キーの無い文字だけのもの（ファイル名、他のプログラムの文言）は文字列のまま、それ以外は `{key?, args}`（`args` の要素は文字列・数・真偽、または入れ子の `Msg`。エラーは `Msg` か文字列）。表の `%s`・`%d`・`%q`・`%v`・`%c` は GUI が埋める。`core` が言葉そのものを要るのは、検索の一致・折り返し・エージェントや git に渡す文だけで、そこは Port の `Text` で UI に訳を借りる。

```go
// core/screen（イメージ。名前と細部は実装の PR で決める）
type Screen struct {
    Rev     uint64      // 作るたびに増える。GUI はこれで抜けを見つける
    AckSeq  uint64      // どの入力（Input.Seq）までがこの画面に入っているか
    Focus   Region      // 今キーを受ける領域
    Files   *Files      // ファイルのペイン
    Status  Status      // 状態行（モード、メッセージ、ブランチ、診断の数 …）
    Cmdline *Cmdline    // ":" と "/" の入力行。無ければ nil
    Overlay []Overlay   // 補完・ホバー・シグネチャ・確認・パレット・メニュー・レビューカード・検索の Dialog・エージェントの変更の承認の Dialog
}

type Files struct {
    Panes  []Pane // 普段は 1 つ、必要なら左右に 2 つ（#264）
    Active int
}

type Pane struct {
    ID         string
    Title      Title    // タイトル行（ファイル名、変更あり、読み取り専用、差分の相手 …）
    Kind       string   // "text" | "image" | "diff" | "preview" | "welcome"
    Viewport   Viewport // 先頭の行、行数、桁数、横スクロール量
    Lines      []Line   // 見えている行だけ
    Cursors    []Pos    // 複数カーソル
    Selections []Range
    Image      *ImageRef // Kind=="image" のとき。実体は blob.get で取る
}

type Line struct {
    No     int          // バッファの行番号（0 始まり）
    Spans  []Span       // {Text, Style} の並び
    Marks  []Mark       // 行番号の横の印（git の変更、診断 …）
    Diag   []Diagnostic // この行の診断（範囲、重さ、文言）
    Guides []int        // インデントガイドの位置
}
```

差分モード・Markdown プレビュー・画像は `Pane.Kind` で分ける。差分は左右の `Pane` を 2 つ返す。

`Pos` は「バッファの行番号 + その行の中の文字（rune）の位置」。UTF-16 などへの変換は描く側がする。結合文字と全角の幅の扱いは、最初の実装 PR（P8）で確かめて固定する。

### 今の `App` のフィールドの分け方

分類は 3 つ。

- **中身**：`core` に移す。
- **TUI**：TUI の描画に残す（GUI では GUI が自分で持つか、いらない）。
- **どちらでもない**：プロセス全体で 1 つ持つもの（サーバー側）。

`type App struct`（`internal/ui/app.go`）の全フィールド。

| フィールド | 分類 | 行き先と備考 |
| --- | --- | --- |
| `root`, `gitTop` | 中身 | `core` のワークスペースのフォルダ。GUI ではワークスペースごとに 1 つの `core` を持つ（フォルダ未定のあいだは、ファイルを持たない `core`） |
| `cfg` | 中身 | サーバー全体の設定 + ワークスペースの設定を `core` が読む |
| `keymap`, `helix`, `mode`, `pending`, `count`, `lastSearch`, `searchBackward` | 中身 | キー操作の状態。`mode` は状態行の表示用に `Screen.Status` へ出す |
| `lastIns`, `recIns`, `replaying` | 中身 | `.` の繰り返し |
| `caret`, `cellSize` | TUI | 端末への出力と、セルのピクセル数。GUI にはいらない |
| `caretAt` | TUI | 今は描画中に書き戻している。`Pane.Cursors` から TUI が計算する形にする |
| `lsp` | 中身 | `lspManager`。サーバーの返事は `core` のイベントとして受ける |
| `w`, `h` | TUI | GUI は領域ごとの大きさを `view.resize` で送る。`core` は領域ごとの行数と桁数だけ知る |
| `focus` | 中身 | 「キーを受ける領域」は `core` が持つ（`Screen.Focus`）。GUI で押した領域は入力に付けて送る |
| `explorer`, `treeTicks` | 中身 | TUI のツリーの選択・開閉は中身（`core.Explorer`。TUI がそこから自分で描く）。GUI のツリーは `tree.*` で別に取り、開閉は GUI が持つ |
| `term`, `hd` | どちらでもない | ターミナルはサーバーのターミナル管理（PTY）が持つ。PTY の起動・読み書き・サイズ変更は `ui/internal/term`（`tea`・lipgloss・`vt` を使わない）に出し、TUI は `term.Session` の出力を `vt` に流して描くだけ（`tui.terminal`）。`kisui serve` のターミナル管理（`server.termManager`）も起動は `term.Start` を使い、リングバッファと `term.ack` の流量制御は `server` に残す。`hd`（herdr のペイン）と tmux・zellij・cmux のペイン（`mux*.go`）は TUI だけで使う（`core` は知らない） |
| `proxy` | どちらでもない | ポート転送の管理はサーバー側に 1 つ |
| `pal` | 中身 | コマンドパレットの状態（`Overlay` に出す） |
| `wsSyms`, `wsClient` | 中身 | プロジェクトのシンボル選択 |
| `search` | 中身 | 検索パネルの状態（`Overlay` に出す。`Overlay.Search`：4 つの入力欄、オプション、状態の行、一致した行の一覧と選んだ行、そのプレビュー。TUI の `drawSearch` と同じ割り付け） |
| `tabs`, `active` | 中身 | 開いているファイルとその順番。#262 でタブバーを無くすので、`Files.Panes` と「次のファイルへ」の操作に置き換わる |
| `jumps`, `jumpIdx` | 中身 | ジャンプリスト |
| `branch` | 中身 | `Screen.Status` に出す |
| `gd` | 中身 | 差分モードの状態（`Screen.Changes` と `Pane.Kind=="diff"`） |
| `confirm`, `confirmQuit`, `confirmClose` | 中身 | 確認の Dialog。`Overlay` の 1 種類にする |
| `card`, `composer` | 中身 | レビューのスレッドと入力。`Overlay` に出す |
| `showSide`, `showTerm`, `showAgent` | TUI | どの領域を出すかは描く側が決める。GUI は購読する領域で表す |
| `sideWPref`, `panelHPref`, `previewPct`, `diffLeftPct`, `explorerPct`, `agentWPref`, `resizeMode`, `resizing` | TUI | ペインの大きさの調整はマス目の話 |
| `cmdOpen`, `cmdKind`, `cmdInput`, `cmdFrom` | 中身 | `:` と `/` の行。`Screen.Cmdline` に出す。`textinput.Model`（bubbles）は外して、文字列とカーソルの自前の型にする |
| `findOpen`, `findInput`, `findOrigin` | 中身 | 検索バー。`textinput.Model` は同じく外す |
| `comp`, `sig`, `sigSeq`, `snip` | 中身 | 補完、シグネチャ、スニペット。`Overlay` に出す。`sigSeq` は古い返事を捨てるための番号 |
| `hoverText`, `hoverScroll`, `hoverWord`, `hoverSeq` | 中身 | ホバー |
| `hoverAt` | 中身 | ペインの中の行と桁（`buffer.Pos`）。P10b で直した |
| `hoverCell` | 中身 | 今は画面の座標（`screenPt`）。ポインタが止まったマスで、重複を省くだけ |
| `ctx` | 中身 | 文脈のプレビュー（`ctxPreview`） |
| `ide`, `props`, `lastSel`, `sentSel` | 中身 + どちらでもない | `ide.Server` はサーバー側に 1 つ（`core` の外。`cli` が作って渡す）。提案（`props` = `core.Proposals`）と選択範囲の通知（`lastSel`, `sentSel` = `core.SelectionTracker`）、ツール一覧（`core.IDETools`）は `core`。提案のスクロールは TUI（先頭の提案は `Overlay` に出す。スクロールは core が持つ） |
| `ag`, `sg` | 中身 | ACP のエージェントと提案パネル。`Screen.Agent` に出す |
| `clipboard` | 中身 | 内部のレジスタ。OS のクリップボードは GUI 側（`clipboard.write` 通知と `input.paste`） |
| `msg`, `msgErr` | 中身 | 状態行のメッセージ。`Screen.Status` に出す |
| `follow` | 中身 | カーソルが見えるようにスクロールする印。`Viewport` を決めるときに使う |
| `dragging` | 中身 | マウスのドラッグ（選択）の状態 |
| `lastClick` | 中身 | ダブルクリックの判定。GUI は `clicks` を付けて送る。TUI は今の判定を残す |
| `askReleases` | TUI | 端末にキーの離しの報告を頼んだか |
| `releases` | 中身 | 端末が「キーを離した」を報告するか。`core.ReleasesReported` の Input で受けて覚える。GUI は最初から押す / 離すを送れる |
| `quitting` | TUI | `tea.Quit` を返した印。`core` は「終了してよい」を Port の `Exit` で伝える |
| `hold`, `holdSeq` | 中身 | 押しっぱなしのスクロール。タイマーは `core` のイベントにする |
| `lineFlip` | 中身 | 行番号の反転表示 |
| `single` | 中身 | 単体編集モード（1 ファイルだけ開き、閉じたら終了） |
| `tabSpans`, `tabOffset` | TUI | 描画中に書き戻している値で、マウスの当たり判定に使う。#262 でタブバーごと無くなる。残る間は、TUI の描画が「描いた結果」として持ち、`core` は持たない |
| `commands` | 中身 | `:` コマンドの表 |
| `mermaid`, `mdImages`, `previewGen` | 中身 | プレビューの画像の生成。画像の実体は `Pane.Image` + `blob.get` |

`tab` 構造体のうち、`img`（`imageView`）は中身（画像を読む）と TUI（ハーフブロック / Kitty で描く）が混ざっているので分ける。`prevCache`・`prevW` は「プレビューを何桁で作ったか」のキャッシュで、桁数は領域の大きさから来る。

### 描画中の書き戻しをなくす

`render` / `renderTabs` / `renderStatus` は描きながら状態を書き戻している（`tabSpans`、`tabOffset`、`caretAt`）。`Screen` を作るのは状態を変えない関数（`core.Screen()`）にして、描く側が必要な計算（タブの位置、カーソルの端末上の座標）を自分で持つ。これを最初のほうの手順にする。

P13-07（#383）では、ファイルを「描く」「中身」に仕分けた。lipgloss を import するのは `split_test.go` の名簿のファイル（`*_draw.go` ほか）だけ、`layout`（ペインのマス目）を使うのは `layout.go` ほかの描く・画面のマス目を扱うファイルだけで、`core` に行くファイルは `editRows`・`textCols`（`layout.go`）のように領域の行数・桁数で尋ねる。どちらも `ui/tui/split_test.go` が見張る。

P13-08（#384）では、マウスの当たり判定（`handleMouse`・`termMouse`・ホバーと検索パネルの画面のマス目の判定。`ui/tui/mouse.go`）と枠の大きさの調整（`resize.go`）を `layout` を使う tui のファイルに寄せ、`core` に行くファイルは `layout` を一切使わない。`renderFrame` は `App` のフィールドを名前で読まず、`ui/tui/frameq.go` の問い合わせ（`focusIn`・`diffMode`・`completing` …。`App` を割ったあとの `core.Screen()` と `core` の問い合わせのメソッドになる）だけを読む。見張るのは `split_test.go`（`TestRenderFrameReadsQueries`）。

次に `App` を `Core`（中身。`ui/tui/app.go` の `type Core struct`）と `App`（`*Core` を埋め込み、端末だけのフィールドを持つ）に分けた。`App` に残すのは上の表で「TUI」の行のフィールド（画面の大きさ、出す領域、ペインの大きさ、端末、キーを離した報告）。`core` に行くファイルはそのフィールドを読まず、`ui/tui/frontend.go` の問い合わせ（`screenW`・`sideShown`・`setSide`・`termShown`・`termRun` …。`App` を割ったあとは `core` が前面に尋ねる呼び出しになる）を通す。`TestCoreFields` が `Core` にそのフィールドが入らないことと、`frontend.go` などの tui に残るファイル以外が読まないことを見張る。

中身のファイルのメソッドは `*Core` に付け替えた。`Core` は前面（`App`）を `frontEnd`（`frontend.go`）として持ち、端末に尋ねることはそれを通す。中身のファイルに `*App` のメソッドは残っていない（`Init`・`Update` は `model.go`、描くものは `*_draw.go`）。`TestCoreMethods` が増えないことを見張る。`Core` を `core` に移すのが残りで、`mdparse.go`（Markdown の字句）から移し始めた（#384 の (3)）。

色は `theme.go`（`Theme` の値だけ。`app.go` に依存しない）と `theme_apply.go`・`styles.go`（lipgloss のスタイルを作る）に割った。`Core` が選ぶのは `Theme` で、スタイルへの反映は前面の `setPalette` が行う（`TestThemeApplyIsFrontEnd` が見張る）。

`styles.go` は lipgloss のスタイル（`bgfg`・`st*`）だけにし、色の値（`c*`）は `colors.go`、セルに合わせる関数（`fit`・`overlay`・`clamp`）は `cells.go` に分けた。tui のファイルが `Core` のフィールドを読まず `coreq.go`・`ptrq.go`・`fitq.go` のメソッドで尋ねる形は `TestFrontEndAsksCore` が、core 行きのファイルが `styles.go` のスタイルで描くのは `TestStylesStayInTui`が見張る。core 行きの 13 ファイルに残っていた描画（`drawAgent`・`drawPalette`・`drawSearch`・`drawHover` ほか）は `*_draw.go` に出し、データ（`Overlay`・`Pane` ほか）だけを渡す形にした。

P13-09（#385）で `Core` を `core` に移し、分割を終えた。`ui/tui` の `App` は `*core.Core` を埋め込み、`tea.Model`（`Init`・`Update`・`View`。`model.go`）を持つ。`Core` は UI を `core.Port` として持ち、`App` がそれを満たす（`ui/tui/port.go`）。tui が `Core` の公開したフィールドとメソッドを使うので、上に挙げた tui の中の見張り（`TestCoreFields`・`TestCoreMethods`・`TestThemeApplyIsFrontEnd`・`TestFrontEndAsksCore`・`TestStylesStayInTui`・`TestRenderFrameReadsQueries`）はやめた。Pane border はパッケージで、`core/deps_test.go`（`TestNoTerminalDeps`）が、`core` が bubbletea・lipgloss・`ui/tui` に依存しないことを見張る。`github.com/charmbracelet/x/ansi` は、Markdown プレビューなどで端末のセルの幅を測る所が残るので、まだ例外にしている。tui の中には、lipgloss を import するファイルと `layout` を使うファイルを限る見張り（`ui/tui/split_test.go`）だけが残る。テストは、振る舞い（`Input` を渡して状態を見る）を `core` に、描画・レイアウト・マウスの座標・端末とマルチプレクサを `ui/tui` に置いた。

（この段落は #448 より前の形の説明で、`core.Workspaces`・`core.NewIn` は #557 で外した。ワークスペースの決まり方と消え方の新しい形は「ワークスペース」の節。）P14（#306）で、1 つのプロセスが `core` を複数持てるようにした。プロセス全体で 1 つのもの（ポート転送とシェル連携のファイル）は `core.Shared`（`core/shared.go`）にまとめ、`core.NewIn(shared, …)` で作った `core` はそれを共有する。TUI は今までどおり `core.New` で 1 つだけ作り、`Shared` もその `core` が持つ（`Close` で閉じる）。テーマと表示の言語はもともとプロセス全体の値（`ActivateTheme`・`i18n.SetLang`）。言語は、TUI では `core.New` がそのルートの設定で決め、`kisui serve` ではホームの設定で起動時に一度だけ決める（`NewIn` は `SetLang` しない）。`kisui serve` は `core.Workspaces`（`core/workspaces.go`）でルートごとに `core` を 1 つ持ち、前面は描く画面がまだ無いので Port は `kisui serve` のサーバー（`Workspaces.SetPort`）で、大きさは GUI が送るまで 80 x 24 とする（`newHeadlessCore`）。`core` を作るのは `workspace.focus` のときで、ファイルを開いている間はシェルがいなくてもワークスペースは残り、どちらも無くなったら `core` を止める。サーバーは `core` を import せず、`server.Cores`（`core/server/cores.go`）を通して `files`・`workspace.close_files` を `core` に尋ねる。`workspace.close_files` は未保存の変更があるファイルを閉じずに残す。止まる前（idle と `server.shutdown`）には `AddBeforeStop` で全部の `core` の未保存の変更を `server.WriteBackup`（`<名前>.bk`）に書く。`core` の `Event` を回す仕組みと、`core` が `server.Workspace`（`ctl`・`ide` の届け先）になるのは、画面の配信（B9）と一緒に入れる。それまでは `Workspace.Do` が 1 つずつ `core` に触らせる。

## 2. 分けていく順番

どの手順も 1 つが 1 つの PR になる大きさにする。手順の最後で `go test ./...` が通り、TUI の見た目と操作が変わらないこと。

#262（タブバーを消す）が先に入ると、`tabSpans`・`tabOffset` の扱いが変わる。P3 はそれを見てから始める。

| # | 手順 | 依存 |
| --- | --- | --- |
| P1 | TUI の描画を固定するテストを足す。代表的な状態（ファイルを開いた、補完、差分モード、確認の Dialog、ホバー、検索）で `render()` の出力を保存して比べる。テストだけ | なし |
| P2 | `core/screen` を作る。`Screen`・`Pane`・`Line`・`Span`・`Style`（意味の名前）・`Overlay` を定義し、テーマの名前 → 色の対応を決める。使うコードはまだ無い | なし |
| P3 | 描画中の書き戻し（`tabSpans`・`tabOffset`・`caretAt`）をやめる。描画関数が結果を返す形にする | P1、#262 |
| P4 | `textinput.Model`（bubbles）を自前の入力行の型に置き換える（`cmdInput`・`findInput`・パレット・検索パネル） | P1 |
| P5 | 入力の型を作る：`Input`（Key / Mouse / Paste / Composition）。`tea.KeyPressMsg` などを `Input` に変えるアダプタを作り、キー処理を `Input` で書く。マウスは「領域 + ペインの中の行と桁」で扱い、画面全体の座標での当たり判定は TUI のアダプタに寄せる | P1 |
| P6 | 非同期の仕組みを `tea.Cmd` から切り離す。`core` が `Event`（タイマー、LSP の返事、ファイルの変化 …）を受け取り、`Effect`（タイマーを予約、LSP に送る、終了する …）を返す形にする。まずタイマー（`hold`、`hoverSeq`、自動保存、`watch`）から | P5 |
| P7a | LSP を `Event` / `Effect` にする（`lspManager`、サーバーの返事、診断、`sigSeq` などの古い返事を捨てる番号） | P6 |
| P7b | 検索 / grep（`searchPanel`）を `Event` / `Effect` にする | P6 |
| P7c | エージェント（ACP、`agentState`、提案パネル）を `Event` / `Effect` にする | P6 |
| P7d | 制御用ソケット（`ControlHandler`、「送って返事を待つ」形）を `core` の `Event` と返事の受け渡しにする | P6 |
| P7e | IDE（`IDEHandler`、`openDiff` のように決定まで返事を待つ呼び出しを含む）を同じ形にする | P6、P7d |
| P8 | ファイルのペイン（テキスト）を `Screen` で作る：バッファ → `Pane`（`Lines`・`Cursors`・`Selections`）。TUI の描画は `Pane` を読んで描くように変える。P1 のテストで見た目が同じことを確かめる | P2、P3 |
| P9 | タイトル行・状態行・コマンド行を `Screen` で作る | P8 |
| P10a | 補完のポップアップを `Overlay` にする | P8、P7a |
| P10b | ホバーを `Overlay` にする（`hoverAt` を「ペインの中の行と桁」に直すのもここ） | P8、P7a |
| P10c | シグネチャのポップアップを `Overlay` にする | P8、P7a |
| P10d | スニペットの状態の表示を `Screen` にする | P8 |
| P10e | 確認の Dialog（`confirm`・`confirmQuit`・`confirmClose`）を `Overlay` にする | P8 |
| P10f | コマンドパレットを `Overlay` にする | P8、P4 |
| P10g | メニュー（`spacemenu`）を `Overlay` にする | P8 |
| P10h | レビューカード（`card`・`composer`）を `Overlay` にする | P8、P4 |
| P11a | 差分モードを `Pane.Kind=="diff"` として `Screen` で作る | P8 |
| P11b | Markdown プレビューを `Pane.Kind=="preview"` として `Screen` で作る | P8 |
| P11c | 画像を `Pane.Kind=="image"` として `Screen` で作る（`imageView` を中身と TUI の描画に分ける） | P8 |
| P12 | エクスプローラ・CHANGES・エージェントのパネルを TUI が自分で描く（`Screen` に入れない。core は `core.Explorer`・`Core.ChangesOf`・`Core.AgentPanelOf` でデータだけを渡す） | P8 |
| P13 | `core` パッケージへ移す。`App` は `core` を持って、`Input` ↔ `tea` と `Screen` ↔ 描画をつなぐだけの薄い bubbletea の Model になる。`internal/ui` を `ui/tui` に改名する | P7a〜P7e、P9、P10a〜P10h、P11a〜P11c、P12 |
| P14 | `core` が複数のワークスペースを持てるようにする（ワークスペースごとに `core` を 1 つ。TUI は今までどおり 1 つだけ作る） | P13 |

- P8〜P12（P10a〜h、P11a〜c を含む）は、`Screen` を作る関数と TUI の描画関数を同じ PR で対にして変える。`Screen` を作るだけで使われない状態にしない。
- 途中は、`App` が `core` の「まだ分けていない部分」を直接持っていてよい。分けた領域の分だけ、`render` が `Screen` を通る。
- P6 とその後の P7a〜P7e が一番大きい。1 つの PR で全部をやらず、サブシステムごとに行う。

## 3. プロトコル

### 土台

- **JSON-RPC 2.0**。要求（`id` あり）・通知（`id` なし）・応答・エラーの形は標準どおり。
- **ssh の標準入出力の上**で送る。標準入力が GUI → shj、標準出力が shj → GUI。標準エラー出力はログ用で、プロトコルに混ぜない。
- **分け方（framing）**：最初は「1 行 1 メッセージ」の JSON（改行区切り。JSON の文字列の中の改行は `\n` にエスケープされるので衝突しない。ACP と制御用ソケットと同じ作り）。`session.hello` で `encoding` を決めるので、あとで MessagePack（長さ付き）に変えられる。メソッドとパラメータの形は変えない。
- **始まりの目印**：ssh で入ると、ログインシェルが標準出力に何か出すことがある（motd など）。`kisui attach` は最初に 1 行 `@@shj-rpc 1@@` を出す。GUI はこの行より前を捨てる。目印のすぐあと（`kisui serve` の出力より前）に、`kisui attach` は自分の `attach.info` を 1 行出す（下の表）。
- **名前**：`領域.動作`（`session.hello`、`term.input`）。**向き**は「→ shj」（GUI から）と「← GUI」（shj から）で書く。
- **エラー**：標準のコードに加えて次を使う。

| コード | 名前 | 意味 |
| --- | --- | --- |
| -32001 | `incompatible_protocol` | プロトコルの major が合わない |
| -32002 | `not_owner` | 引き継がれたあとの古い GUI が要求した |
| -32003 | `not_found` | ワークスペース・ターミナル・ファイルが無い |
| -32004 | `denied` | 権限が無い、またはワークスペースの外 |
| -32005 | `busy` | 上限を超えた、またはターミナルでプログラムが動いている |
| -32006 | `password_required` | DB の接続のパスワードがどこにも無い、または DB が断った（「DB」の節） |
| -32007 | `db_error` | DB がログインか SQL を断った、または SQL が取り消された（「DB」の節） |

### つなぐ・引き継ぐ・切れる

| メソッド | 向き | パラメータ → 結果 |
| --- | --- | --- |
| `attach.info` | ← GUI | 通知 `{executable, version, commit, channel, env?}`。`kisui serve` ではなく `kisui attach` が、目印のすぐあとに 1 回だけ出す。その `kisui attach` 自身の kisui の実行ファイル（絶対パス）と版（`version`・`commit`・`channel` は `session.hello` の `shj` と同じ形）と、新しい `kisui serve` に渡す環境変数（`server.handover` の `env`。今は `kisui attach` が受けた `KISUI_SHJ_DIR` だけ）。GUI は版が違うときの切り替えに使う（下の「版が違うとき」）。知らない GUI は無視する |
| `session.hello` | → shj | `{protocol: {major, minor}, client: {name, version, kind: "web"\|"native"}, encoding: ["json", "msgpack"], resume?: {serverId, rev}, capabilities?: [...]}` → `{protocol, encoding, shj: {version, commit, channel}, serverId, startedAt, supersedes?: {client, connectedAt}, capabilities: [...], workspaces: [...], rev}` |
| `session.bye` | → shj | `{}` → `{}`。GUI を閉じるとき。shj とシェルは止めない |
| `session.superseded` | ← GUI | 通知 `{by: {client, connectedAt}}`。後からつないだ GUI に引き継がれたとき、前の GUI に送ったあと接続を閉じる。GUI は「別の GUI に移りました」と出す |
| `session.ping` | → shj | `{}` → `{}`。生きているかの確認（GUI が 15 秒ごと。ssh が黙って切れたときに気づく） |
| `server.info` | → shj | `{}` → `{shj, serverId, pid, uptime, lastClientAt, idleStopAt, workspaces: n, terminals: n}` |
| `server.shutdown` | → shj | `{force?: bool}` → `{terminals: n}`。ターミナルが動いていると `force` が無い限り `busy` で断る。GUI は確認を出してから送る |
| `server.handover` | → shj | `{executable, env?}` → `{pid}`。`executable`（絶対パス）の `kisui serve` に、ペインのシェルと画面を消さずに入れ替わる。`env`（`{名前: 値}`）は新しい `kisui serve` に渡す環境変数（下の「環境変数」）。`pid` は新しい `kisui serve` の pid。返事のあと、古い `kisui serve` は GUI の接続を閉じて終わる。失敗したら `internal_error`（古い `kisui serve` はそのまま動き続ける）、`executable` が実行ファイルの絶対パスでなければ `invalid_params`、止まる途中・別の引き継ぎの途中なら `busy`。`capabilities` に `server.handover` があるときだけ使える。手順は「`kisui serve` の引き継ぎ」の節 |

- **Window の `capabilities`**（#511）：`session.hello` の引数の `capabilities` は、その Window が受けられる通知の印（今は `window.run` だけ。下の「Window に頼むコマンド」）。serve は Window（owner）ごとに覚え、印の無い Window には、その通知を送らずに断る。古い Window は送らず、古い serve は知らずに無視する。返事の `capabilities`（serve が受けられること）とは向きが逆。
- **バージョンの確認**：今の版は 5.0。`protocol.major` が合わないと `incompatible_protocol`（`data` は `{protocol: {major, minor}}`。serve の話す版）。`protocol.minor` は上がっても互換（足されるだけ）。知らない通知は無視し、知らないメソッドは `-32601`。新しい機能は `capabilities` の文字列で見分ける。
  - **1 つ前の major の serve**（#552）：GUI を更新しても、前の版の `kisui serve` は動き続けている。GUI は、自分の major の `session.hello` が `incompatible_protocol` で断られ、`data.protocol.major` が 1 つ前の major（今は 4）なら、同じ接続で、その major の `session.hello` を送り直す（断られた `session.hello` は、serve の状態を変えていない）。これは、新しい版への切り替え（下の「版が違うとき」の `server.handover`）を頼むためだけで、ほかの要求は送らず、返事の `workspaces` も読まない（前の major の形なので）。切り替わったら、新しい serve に自分の major でつなぎ直す。切り替えを頼めない（`server.handover` が無い・`attach.info` が無い）・断られたときは、その serve を使わず、つながらなかったことにして、serve が断った理由（と、切り替えが断られた理由）を出す（つなぎ直しは繰り返さない）。これより古い major の serve と、GUI より新しい major の serve には、つながらない。
- **`kisui serve` と GUI の版が違うとき**（#8）：GUI は、`session.hello` の `shj`（動いている `kisui serve` の版）と、`attach.info`（GUI と同じ版の kisui。ローカルは同梱のもの、リモートは「ssh 越しに kisui を起動する」の 1 の場所）の `version`・`commit` を比べる。どちらかが違い、`capabilities` に `server.handover` があれば、ユーザーに聞かずに `server.handover`（`executable` と `env` は `attach.info` のもの）を頼む。シェルも画面も消えないので聞かない。ローカルとリモートで同じ動き。
  - 比べるのは GUI の版の文字列ではなく kisui どうし（同じ作り方の `buildinfo`）。同じリリースの GUI と kisui は同じになり、nightly どうし（`version` は `X.Y.Z` だけ）は `commit` で見分けられる。
  - 頼んでから、新しい `kisui serve` につなぎ直し終わるまで、GUI は「新しい版に切り替えています」と出す。古い `kisui serve` には `connected` にならない（ペインは古い serve に `term.attach` しない）。
  - 返事が来たら、古い serve が接続を閉じるのを待たずに、同じ `serverId` の `resume` でつなぎ直す（つなぎ直しの回数は数え直す）。新しい serve は同じ状態を持つので、ペインは `term.attach` で引き継ぐ前の画面のまま続く。
  - 断られたら（`internal_error` など）、古い `kisui serve` のまま使い続け、「<マシン> の kisui を新しい版に切り替えられませんでした」と理由を右下に出す。返事の前に接続が切れた・120 秒たっても返事が無いときは、普通のつなぎ直しに任せる。
  - 頼むのは、マシンにつなぐ（`Session`）ごとに 1 回だけ。切り替えた先の版がまだ違っても、断られても、つなぎ直すたびに繰り返さない。
  - `capabilities` に `server.handover` が無い `kisui serve`（#7 より前）は、何もせずにそのまま使う（ユーザーが 1 回だけ手で終わらせる）。`attach.info` が無い（`SHIJIMI_REMOTE_KISUI` で古い kisui を指したなど）ときも頼まない。
- **引き継ぎ**：サーバーが受けつける GUI は常に 1 台。2 台目の `session.hello` が来たら、1 台目に `session.superseded` を送って閉じ、2 台目に引き継ぐ。1 台目が出した返事前の要求は捨てる。閉じ損ねた 1 台目からの要求は `not_owner`。
- **切れる**：標準入出力が閉じたら、GUI がいなくなったとみなす。状態（ワークスペース、ターミナル）は残り、`lastClientAt` を覚える。
- **つなぎ直す**：新しい `session.hello` で `resume: {serverId, rev}` を送る。同じ `serverId` なら状態（ワークスペース、ターミナル）が残っているので、ターミナルは `term.attach` で取り直して続けられる。`serverId` が違えば shj が作り直されたので、GUI はワークスペースの一覧から取り直す。
- **止まる**：`lastClientAt` から 7 日（`config.toml` の `[server] idle_stop_days`、0 で止まらない）つながらなければ、`kisui serve` は終わる。つながっている間は止まらない。ターミナルでシェルが動いていても止まる（そのシェルは SIGHUP で終わる）。ワークスペースの一覧は、止まる前に保存して次の起動で作り直す（「ワークスペース」の節の「`kisui serve` が止まったあと」）。`[server] idle_stop_days` は `~/.config/kisui-terminal/` の `config.toml` と `config.local.toml`（nightly は `kisui-terminal-nightly/`）だけで有効（shijimi-editor の設定は読まない）。

### 外したメソッド（#557）

次のメソッドは、GUI のファイルのペインと一緒に外した。`kisui serve` は知らないメソッドとして `-32601` を返す。以前の GUI がつなぐと `protocol.major` の食い違い（`incompatible_protocol`）になる。

- 画面：`view.subscribe`・`view.resize`・`screen.get`・`screen.update`・`screen.ack`・`theme.get`・`theme.changed`・`i18n.get`・`i18n.changed`・`blob.get`
- 入力：`input.key`・`input.composition`・`input.mouse`・`input.paste`・`input.focus`・`command.run`・`file.open`
- shj から GUI への通知：`clipboard.write`・`resize.start`・`resize.key`・`resize.reset`・`url.open`（どれも `core` が `Port` で頼んでいたもの）

画面の差分の送り方・入力の変換・ファイルのペインの描き方は、このリポジトリの履歴（#557 より前）に残っている。

### shj から GUI への通知（その他）

| メソッド | 向き | パラメータ |
| --- | --- | --- |
| `pane.show` | ← GUI | `{workspaceId, termId}`。連携している shj が端末のコマンドでペインを出した（「shj のペイン」）。隠していれば戻し、そのペイン（ターミナル）を active にしてキーを向ける。`workspace.changed` のあとに届く |
| `pane.hide` | ← GUI | `{workspaceId, termId?}`。連携している shj がペインを隠した。`termId` はその shj が動いているペインで、GUI はそのペインにキーを向けて、そのペインだけを出す（`Ctrl+Shift+M` と同じ表示） |
| `browser.open` | ← GUI | `{workspaceId, url}`。連携している shj・`kisui open <URL>` が URL を開くよう頼んだ。GUI は、内蔵ブラウザを有効にしていればそのワークスペースの新しいタブ（#203）、無効なら手元の外部ブラウザ（OS 既定のブラウザ）で開く（ペインは作らない。リモートのマシンの localhost 系の URL は、`kisui relay` の中継越しの URL で開く。下の「ブラウザの URL を開く」）。#96 より前の GUI は知らない通知として無視する |
| `explorer.focus` | ← GUI | `{workspaceId}`。フォーカスしているペインの shj が `Space e` でファイルエクスプローラへのフォーカスを頼んだ。そのワークスペースにフォーカスしているときだけ、サイドバーのツリーの行（shj が出しているファイル、無ければ最初の行）にキーを向ける。Esc で今使っているターミナルに戻る |
| `changes.focus` | ← GUI | `{workspaceId}`。フォーカスしているペインの shj が `Space g c`・`cmd.diffchanges` でサイドバーの CHANGES へのフォーカスを頼んだ（`PaneRequest` の `op: "changes"`。#45）。そのワークスペースにフォーカスしているときだけ、CHANGES の行（shj が差分を出しているファイル、無ければ最初の行）にキーを向ける。Esc・q で今使っているターミナルに戻る |
| `toast.copied` | ← GUI | `{workspaceId}`。フォーカスしているペインの shj が、マウスで選んだ文をコピーした（`PaneRequest` の `op: "copied"`。#703）。GUI は「コピーしました」（`copiedNotice`）を出す |
| `notify` | ← GUI | `{level, text}`。画面に出さない通知（接続のログなど） |

- サイドバーとの境目は GUI が持つ。`Cmd+R`（Mac）・`Ctrl+Shift+R`（Linux）のリサイズモードは GUI が受けて、`Tab`・`Shift+Tab` で動かす境目を替え（最初はサイドバー、次からペインどうしの境目を木の順に。選んだ境目は光る）、`←` `→`（`h` `l`）か `↑` `↓`（`k` `j`）で動かす（縦の境目は左右、横の境目は上下だけ効く。サイドバーは 20px ずつ、ペインどうしの境目は 2% ずつ）。`=` で選んでいる境目を元の大きさ（ペインどうしは半分ずつ）に戻し、`Esc`・`Enter`・`q`、入るキーをもう一度押すと終わる。ペインどうしの境目はマウスでもドラッグできる（ペインの間の 6px の隙間にだけつまみを置き、端末の字の上には重ねない。ダブルクリックで半分ずつ）。動かした割合は Main Window が木に持つ（下の「ペインの配置」）。`Space w r` は GUI が取らず、`shj` に渡す（`shj` 自身のリサイズモード）。

### ターミナル

`Screen` には変換しない。PTY の出力をそのまま流す。ターミナルは**サーバー全体で持ち**、**ワークスペースごとに、1 つ以上のターミナル（個数に上限は無い）**を持つ。ワークスペースのターミナルはどれも同じ扱いで、特別な 1 つ（前の「プライマリターミナル」）は無い（#552）。どのワークスペースに属するかは作るときに決まり、cwd からは決まらない（次の節）。

- **最初のターミナル**：ワークスペースを作ると同時に、ターミナルが 1 つできる（`workspace.create`）。あとから足すターミナル（`term.create`）と扱いは同じで、`term.close` で閉じられ、シェルが終われば閉じる。
- **ターミナルが閉じるとき**：`term.close`（GUI の `Cmd+W`・ターミナルのタブの Dialog の `x`）・`kisui pane close`・シェルが終わったとき（`exit`・Ctrl+D・プロセスが落ちた）。どのターミナルでも同じ。ワークスペースの最後のターミナルが閉じると、ワークスペースも閉じる（「ワークスペース」の節の 11）。
- **足すターミナル**：2 つ目以降（個数に上限は無い）は `term.create` で作る。
- ワークスペースのフォルダ（File tree の根など）は、フォーカスしているペインのシェルの cwd から求める（「ワークスペース」の節の「フォーカスしているペイン」「フォルダの決め方」。#550）。
- **始めるフォルダ（#550）**：新しいシェルは、頼んだペインのシェルの cwd で始める。serve は、頼まれたときに、そのシェルの cwd を OS から読み直す（1 秒に 1 回の見回りを待たない。`cd` した直後に分けても、移った先で始まる）。
  - 分割（`term.create` の `split.target`・`kisui pane split`）：分けるペインの cwd。
  - 新しいターミナルのタブ（`workspace.create` の `from`）：今のタブの、フォーカスしているペインの cwd。
  - `kisui pane open`：打ったペインの cwd（`--cwd` があればそれ）。
  - shj が開くペイン：shj が渡した cwd。無ければ、その shj が動いているペインの cwd。
  - 終わったペインを始め直す（`term.restart`）：そのペインの最後の cwd。
  - 頼んだペインが分からない（`split` の無い `term.create`）・ターミナルでないペイン（動画など）を分けるときは、フォーカスしているペインの cwd。
  - どれも、その cwd のフォルダがもう無ければ、そのマシンの `[server] start_dir`（無ければ `~`）。フォルダを指さずに作る新しいワークスペース（見出しの [+]）は、今までどおり `startDir` → `start_dir` → `~`。
- **Window が決める、始めるフォルダとシェル（#485）**：新しいターミナルが始まるフォルダとシェルを、手元（GUI が動く PC）の設定だけで、マシンごとに決められる。リモートのマシンの設定ファイルは、だれも書き換えない。
  - **設定**：リモートのマシンは手元の `[[gui.machines]]` の項目の `start_dir` と `shell`、手元のマシンは手元の `[server]` の `start_dir` と `shell`（手元の `kisui serve` も同じファイルを読む）。どちらも、そのマシンでのパス（絶対パスか、`~` で始まるパス。`~` はそのマシンのホームで、開くのはそのマシンの serve）。`shell` はシェルのファイルのパスだけで、引数は書けない（シェルの名前で起動の包み方を決めている（`core/server/shell_integration.go`）ので、引数を足す余地を作らない。足したいことは、シェルの起動ファイルに書ける）。
  - **渡し方**：GUI は、ターミナルを始める要求に付けて渡す。`workspace.create` の `startDir`・`shell`、`term.create`・`term.restart` の `shell`。GUI は、要求のたびに設定ファイルを読み直す（`[server]` を起動のときに 1 度だけ読む serve を止めずに、設定を変えた次のターミナルから効かせるため。読めない間は、最後に読めたものを使う）。書いていない項目は、空の文字列で渡す。実装は `ui/gui/src/features/sessions/termDefaults.ts`・`session.ts`、serve は `core/server/shell.go`。
  - **印**：受けられる serve は、`session.hello` の `capabilities` に `workspace.create.shell` を入れる。GUI は、この印の無い（古い）serve には `startDir` も `shell` も送らない（古い serve は今までどおりに始める）。
  - **フォルダの順**：`workspace.create` の `from`（今のタブ。そのフォーカスしているペインのシェルの cwd。#550）→ `dir`（その 1 回の指定。`kisui pane open` の打ったペインの cwd か `--cwd`。`from` を知らない古い serve のために、GUI が `from` と一緒に送る今のタブのフォルダ）→ `startDir`（Dialog の設定の、そのマシンの始めのフォルダ）→ そのマシンの `[server] start_dir` → `~`。前のものが無い・絶対パスのフォルダでないときに、次のものを使う（断らない。`dir` の今までの決まりと同じ）。
  - **`requireDir`（#607）**：`workspace.create` に `requireDir: true` を付けると、上の順を使わず、`dir` のフォルダでだけ始める。Workspace context に登録したパスを開くときに GUI が送る（登録したフォルダが無いときに、黙って別のフォルダで開かないため）。`dir` の `~` と `~/x` は、そのマシンのホームに直す（`~user` の形は直さずに断る）。空・相対パス・制御文字入り・4096 バイトを超えるもの・フォルダでないものは、ワークスペースを作らずに `invalid_params`（`data` は `{reason: "dir", why}`。`why` は、形が違えば `"form"`、フォルダが無い・フォルダでなければ `"missing"`）。`from` と `startDir` は使わない（`shell` は使う）。受けられる serve は、`capabilities` に `workspace.create.requireDir` を入れる。GUI は、この印の無い（古い）serve には送らず、そのマシンのパスを開く操作を出さない。実装は `core/server/shell.go` の `requiredDir`。
  - **`term.create` の `dir`（#610）**：`term.create` に `dir` を付けると、分けるペインの cwd を使わず、`dir` のフォルダでだけ始めるペインを足す。Workspace context に登録したパスを、今のタブのペインで開くときに GUI が送る。確かめは `requireDir` と同じ（`requiredDir`）：`~` と `~/x` は、そのマシンのホームに直す。シンボリックリンクはたどり、たどった先がフォルダかを確かめる。空・相対パス・`~user` の形・制御文字入り・4096 バイトを超えるもの・フォルダでないものは、ペインを足さずに `invalid_params`（`data` は `{reason: "dir", why}`。`why` は `"form"` か `"missing"`）。黙って別のフォルダでは始めない。受けられる serve は、`capabilities` に `term.create.dir` を入れる。GUI は、この印の無い（古い）serve には送らず（古い serve は `dir` を無視して、分けるペインの cwd で始めるため）、そのマシンのパスをペインで開く操作を出さない。パスのマシンが、今のタブのマシンと違うときも、GUI はペインで開く操作を出さない（1 つのタブに 1 つのマシン）。
  - **シェルの順**：要求の `shell` → ワークスペースが覚えているシェル → そのマシンの `[server] shell` → そのマシンの `$SHELL` → `/bin/sh`。要求の `shell` が実行できるファイルでなければ、別のシェルに替えずに `invalid_params`（`data` は `{reason: "shell", shell: 確かめたパス}`）で断る。黙って別のシェルで始めると、設定の間違いに気づけないため。GUI は、設定の直し方を添えて知らせる。**そのマシンの `[server] shell` は別**：無い・実行できないファイルでも、serve は起動し（`config.Load` は形だけを確かめる）、ターミナルを始めるたびに確かめて、使えなければ `$SHELL` で始める。警告は serve のログ（`serve.log`）に、パスごとに 1 度書く（`core/server/shell.go` の `defaultShell`）。設定の間違い 1 つで、そのマシンのターミナルを 1 つも開けなくしないため（serve が起動しないと、Window はつなげない）。要求の `shell` が、そのマシンの `[server] shell` と同じファイルのときも、断らずに同じ扱いにする（手元のマシンでは、GUI が `[server] shell` をそのまま渡すので）。それ以外の要求の `shell` を断るままにするのは、Dialog で選んだ値で、断れば Dialog に理由を出せるから（serve のログは、ふだん見ない）。
  - **serve が覚えるシェル**：serve は、GUI が最後に渡した `shell`（書いた形のまま）をワークスペースごとに覚える（`workspaces.json` の `shell`。引き継ぎでも渡す）。GUI を通さずに始まるシェル（止まった serve が作り直すワークスペース（「ワークスペース」の 9）、`kisui pane split` と shj が足すペイン）と、`shell` の無い要求（古い GUI）に、同じシェルを使うため。空の `shell`（`""`）は「そのマシンの既定に戻す」で、覚えていたものを忘れる。覚えていたシェルが実行できなくなっていたら、断らずにそのマシンの既定で始める（ワークスペースを失わないため）。`startDir` は覚えない（ペインごとの cwd を保存するので。「ワークスペース」の 9）。
  - **そのマシンの既定は、使うたびに読み直す**：serve は、`[server]` の `start_dir` と `shell` を、起動のときだけでなく、使うたび（ターミナルを始めるたび）に設定ファイルから読み直す（`core/server/shell.go` の `machineDefaults`）。手元のマシンでは、Dialog の設定と serve の `[server]` が同じファイルなので、起動のときの値を持ち続けると、設定から消した値（Dialog は空で渡す）が serve を止めるまで残るため。リモートのマシンで、そのマシン自身の `[server]` を変えたときも、次のターミナルから効く。設定に間違いがある間は、最後に読めた値を使う。`idle_stop_days` は今までどおり、起動のときに読む。
  - **環境変数 `SHELL`**：始めるシェルがそのマシンの `$SHELL` と違うときは、そのシェルの環境変数 `SHELL` を始めるシェルにする（中で動くプログラムが `$SHELL` で開くシェルを揃える）。
  - **確かめる範囲**：GUI は、設定を読むとき・Dialog から書くときに、リモートのマシンの値は形だけを確かめる（有るかは手元で分からない）。手元のマシンの `[server]` は kisui が確かめる。設定の間違いで `kisui serve` が起動しないのは、`start_dir` のフォルダが無いとき（「ワークスペース」の 17）と、`shell` の形が違うとき（絶対パスでも `~/…` でもない）だけ。`shell` のファイルが無い・実行できないときは、起動して `$SHELL` で始める（上の「シェルの順」）。Dialog から書くときは、殻が先に確かめて、通らなければ書かない（`ui/gui/src-tauri/src/config_terminal.rs`）。殻は、`start_dir` は有るフォルダ、`shell` は実行できるファイルであることまで確かめる。`shell` は kisui より厳しい：Dialog で入れた値は、その場で理由を出せるので、使えない値を書かせない。

| メソッド | 向き | パラメータ → 結果 |
| --- | --- | --- |
| `term.create` | → shj | `{workspaceId, cols, rows, shell?, env?, split?: {target, dir}, dir?: string}` → `{termId, pid, cwd}`。ワークスペースにターミナルを足す。分けるペイン（`split.target`）のシェルの cwd で始める（上の「始めるフォルダ」。#550 より前の serve は、ワークスペースのフォルダで始める）。`split` は足す場所で、ペイン `target`（`terms`・`extras` の id）を `dir`（`"right"`・`"down"`・`"left"`・`"up"`）に分ける（`Workspace.places` で Window に返る）。無ければ Window が決める（下の「ペインの配置」）。分けた後のペインが最小の大きさ（列 20・行 5）を下回る分割は `busy`（理由は `message`）。`target` が無ければ `not_found`、`dir` が正しくなければ `invalid_params`。ペインの数に上限は無い。`shell` は始めるシェル（上の「Window が決める、始めるフォルダとシェル」。無ければワークスペースが覚えているシェル、それも無ければそのマシンの既定。実行できなければ `invalid_params`。GUI は、`capabilities` に `workspace.create.shell` がある serve にだけ送る。この印の無い serve は、`shell` をそのまま起動し、`~` を開かず、覚えない）。トップの `dir`（`split.dir` とは別。#610）は始めるフォルダで、あれば、分けるペインの cwd を使わず、そのフォルダでだけ始める（「ターミナル」の「`term.create` の `dir`」。絶対パスか `~`・`~/x`。フォルダでなければ、ペインを足さずに `invalid_params`、`data` は `{reason: "dir", why}`）。受けるのは `capabilities` に `term.create.dir` がある serve だけ（古い serve は無視して、分けるペインの cwd で始めるので、GUI は確かめてから送る）。ワークスペースの最初のターミナルは `workspace.create` が作る |
| `term.list` | → shj | `{}` → `{terms: [{termId, pid, cwd, workspaceId, title, cols, rows, alive}]}` |
| `term.attach` | → shj | `{termId}` → `{seq, snapshot (base64), cols, rows}`。つなぎ直したとき・溢れて欠けたときに、画面の状態を取り直す。`snapshot` は、`kisui serve` がペインごとに持つ coneko-term（`Terminal::serialize`）の書き出しで、`seq` までの出力を全部反映した画面・scrollback（5000 行）・モード（代替画面、カーソル、kitty キーボードのフラグ、マウス報告、bracketed paste ほか）。先頭の RIS で始まり、問い合わせは入っていない。`seq` は書き出した時点のバイト数の累計で、これより先の `term.output` が抜けも重なりもなくつながる。過去の出力のバイト列は返さない（そこに入っている端末への問い合わせに GUI の coneko-term がもう一度返事をして、シェルに文字が届くのを防ぐ）。`kisui serve` が画面の状態を作れないときは `internal_error` |
| `term.close` | → shj | `{termId}` → `{}`。ターミナルのペインを閉じる（シェルに SIGHUP を送る）。どのターミナルでも閉じられる（#552）。ワークスペースの最後のターミナルを閉じると、ワークスペースも閉じる（`workspace.close` の `force` と同じで、動いているプログラムは聞かずに終わらせる。`workspace.changed` の `removed` が、返事より先に届く）。ターミナルがもう無ければ `not_found` |
| `term.restart` | → shj | `{termId, shell?}` → `{pid, cwd}`。コマンドが終わっても残したペイン（下の「残すペイン」）に、新しいシェルを始める（`termId` はそのまま）。`shell` は `term.create` と同じ（`capabilities` に `workspace.create.shell` がある serve だけが受ける。古い serve は無視する）。終わったターミナルが残るのは、`kisui pane open` のコマンドが終わったときだけ（ほかのターミナルは、終わると serve が閉じるので `not_found`。「ワークスペース」の 11）。残したペインでないターミナルに送ると `denied`。そのペインの最後の cwd（そのフォルダがもう無ければ `start_dir`）で始める。シェルがまだ動いていれば `busy` |
| `term.resize` | → shj | `{termId, cols, rows}` → `{}` |
| `term.input` | → shj | `{termId, data (base64)}` → `{}`。coneko-term が作ったバイト列をそのまま PTY に書く |
| `term.cd` | → shj | `{termId?, path, workspaceId?}` → `{}`。シェルに `cd -- '<path>'` を打つ。`workspaceId` があれば、`termId` の代わりに、そのワークスペースのフォーカスしているターミナルのペイン（フォルダを求めた元のペイン。「フォーカスしているペイン」）に打つ（#550。ワークスペースが無ければ `not_found`。GUI は `workspaceId` だけを送る）。`path` が無ければ `invalid_params` で断る。ツリーの「ここへ移動」が使う。制御文字（C0・DEL・C1）を含むパスは何も打たず `invalid_params` で断る。入力の途中の行に続けて実行されないよう、先に Ctrl+E・Ctrl+U で行を消す。シェルのほかにプログラムが前面で動いていれば（`workspace.close` の `running` と同じ判定）何も打たず `busy`（`data.reason` は `running`）で断る |
| `term.output` | ← GUI | 通知 `{termId, seq, data (base64)}`。PTY の出力。`seq` はバイト数の累計 |
| `term.ack` | → shj | 通知 `{termId, seq}`。GUI が処理したバイト数。shj は `seq` から 256 KiB より先までは送らない。このとき PTY は読み続けてリングバッファに溜め、溢れた分は捨てる（GUI が止まってもシェルは止めない。捨てた分は `term.attach` の書き出しで取り直す。リングバッファは、この送り出しのためだけに持つ）（`yes` のような大量の出力で回線と WebView が詰まらないように） |
| `term.exit` | ← GUI | 通知 `{termId, code?, signal?}`。シェルが終わった。serve が、終わったターミナルのペインを閉じる（最後のターミナルなら、ワークスペースを閉じる）のが先で、そのあとに届く（このとき `termId` のターミナルはもう無く、`term.attach` は `not_found`。残したペイン（下の「残すペイン」）は閉じないので、`term.attach` が通る）。`code` は、`kisui serve` が引き継いだシェル（前の `kisui serve` が始めたもの。子ではないので終了コードが分からない）では無い。送り残した `term.output` より先に届くことがある（GUI は `term.exit` のあとも `term.attach` で画面を取り直して残りを受ける）。溢れて捨てられた分は `term.output` の `seq` が飛んで届くので、欠けは `seq` の連続性で分かる |
| `term.title` | ← GUI | 通知 `{termId, title}` |

- **残すペイン**：終わったターミナルが `alive: false` のまま残るのは、`kisui pane open` のコマンドが終わったときだけ（ペインも、ワークスペースも消さない）。残すかどうかは、ワークスペースの何番目のペインかではなく、ペインごとの印（`core/server/term.go` の `terminal.keepOnExit`）で決める（#552）。印は、`workspace.create` の `argv`（`kisui pane open` のコマンド）で始めたペインに付き（`closeOnExit` を付けたもの（Workspace context のメモを書くエディタ）には付かない）、`term.restart` でシェルを始めると外れる。印の無いターミナル（シェルと、`kisui pane split` のコマンド）は、終わると serve が閉じるので残らない（「ワークスペース」の節の 11）。
- JSON では base64 にするので出力が約 1.33 倍になる。MessagePack に変えれば生のバイト列で送れる。「速さが足りなければ MessagePack に」が一番効くのはここ。
- ターミナルの中身を読む `ui/tui/vt` は TUI だけで使う。GUI ではサーバーは PTY のバイト列をそのまま中継する（ふだんの `term.output`）。画面の状態はペインごとの coneko-term（`core/internal/emulator`、wasm）が別に持ち、`term.attach` で取り直すときだけ使う。コマンドの終了を知らせる印（`command-end`、`shellint`）は、サーバーでは取り出さない（B6 で確かめた）。バイト列は coneko-term にそのまま届くので、印が要る機能は GUI の側（coneko-term の `registerOscHandler`）で拾う。サーバーが出力から読むのはタイトル（OSC 0 / 2）だけ。
- GUI の側（F1）で決めた細部（`ui/gui/src/features/terminal/link.ts`）：
  - `term.output` の `seq` は、そのかたまりの終わりのバイト数の累計。GUI は書いた分の `seq` を覚え、かたまりの始め（`seq` − 長さ）がそれより先なら欠けとみなして `term.attach` で取り直す。重なる分は捨てる。
  - `term.ack` は coneko-term が書き終えた（`write` のコールバックが来た）ときに返す。画面が遅れると shj が送るのを待つので、大量の出力でも WebView が詰まらない。
  - `term.attach` の返事を受け取ったら、画面を `reset` してから `snapshot` を書き、`seq` を覚える。取り直した分は ack の範囲の外なので、coneko-term が書き終えるまでは次の `term.attach` を送らず、その間の欠けは書き終えてから 1 回だけ取り直す（coneko-term に積まれる量を「書き出し 1 回分 + ack の範囲」までにする）。書き出しは画面を置き換えるので、終わっても残ったペイン（`kisui pane open` のコマンド）の「Enter でシェルを開く」の知らせは、取り直したあとにもう一度出す。
  - `term.attach` の返事を待つ間に届いた `term.output` は取っておき、返事のあとに `seq` でつなぐ（`seq` までの分は書き出しに入っているので捨て、それより先の分を書く。欠けがあれば取り直す）。`kisui serve` は、`term.attach` を受けた時点で `seq` までを送った・ack したものとして続きを流すので、返事より先に `seq` より先の `term.output` が届くことがある。キー入力はその間も送る（`yes` を止める Ctrl+C を落とさない）。`term.create` の返事より先に `term.output` が届くことがあるので、作ったら `term.attach` で取り直す。
  - 右のペインに出すのは、フォーカスしているワークスペース（無ければ最初につながったマシンの最初のワークスペース）のターミナル。シェルが終わったら、`kisui serve` がそのペインを閉じる（最後のターミナルなら、ターミナルのタブごと。`workspace.changed`）ので、GUI は知らせを出さず、Enter も待たない（ターミナルが `kisui serve` に無い = `term.attach` が `not_found`・`term.list` に無いときは、作り直せないので何も出さない）。終わってもペインが残るのは `kisui pane open` のコマンドが終わったとき（上の「残すペイン」）で、このときだけ知らせを出し、Enter で `term.restart` する。画面を外している間や切れている間に終わると `term.exit` が届かないので、付け直し・つなぎ直しのあとに `term.list` で生きているかを確かめ、`term.input`・`term.resize` が `not_found` のときも `term.list` で確かめる。
- GUI の側（F2）：帯を押して `workspace.focus` が受け付けられたら、そのワークスペースのターミナルに切り替え、画面の状態を取り直して描く（前のシェルは止めない）。どのワークスペースにも必ずターミナルが 1 つはあるので、ターミナルを探して作る処理は要らない。切り替えたターミナルの大きさが画面と違えば `term.resize` で合わせる。
- GUI の側（F4。`ui/gui/src/features/terminal/group.ts`・`grid.ts`）：右のペインには、フォーカスしているワークスペースのターミナル（`Workspace.terms`）を、Main Window の持つ木（下の「ペインの配置」）の通りに並べる。Mac は `Cmd+D` で今のペインを右に、`Cmd+Shift+D` で下に分け（iTerm2 と同じ）、ほかは `Ctrl+Shift+D` で右、`Ctrl+Shift+E` で下に分ける。分けるときは `term.create` に `split` を付け、新しいペインにキーを向ける。以前の `Ctrl+Shift+T`・`Cmd+T` は無くした（分ける向きを選べないため）。`Cmd+W`（`pane.close`）は、キーを向けているペインを `term.close` で閉じ、並び直して隣にキーを向ける（どのペインでも閉じられる。#552。最後のターミナルを閉じると、`kisui serve` がターミナルのタブごと閉じる。そのときは、タブが一覧から消えるまでペインを出しておく）。ターミナルのシェルが終わったら（`exit`）、`kisui serve` がそのペインを閉じ、最後のターミナルならターミナルのタブごと閉じる（GUI は `term.close` を送らず、一覧に合わせるだけ。「ワークスペース」の 11）。`kisui pane open` のコマンドが終わったペインだけは残り、「Enter でシェルを開く」を出して、Enter で `term.restart` する。`Ctrl+Shift+矢印` は、キーがターミナルに向いているとき（フォーカスしているペインだけを出していないとき）だけ GUI が受けて隣へ移る。移る先は、描かれる位置で辺が接しているペインで、今のペインの上端（左右）か左端（上下）にかかるものを選ぶ。今使っているペインは、上端にマシンの色の線を引く（タブの見出しは作らない）。並べたとき（2 つ以上）は、今使っているペイン（フォーカス）の 4 辺にマシンの色の細い枠（1px）を引く。どのペインかを示すのは、この枠だけ（最初のペインを示す左上の三角 `PrimaryMark` は、#552 で無くした）。1 つだけのときは枠を引かない。F2 でワークスペースを移したときは、並べるターミナルがそのワークスペースのものに替わり、今使うのは、そのワークスペースで最後にキーを向けていたペインになる。
- GUI の側（フォーカスしているペインだけを出す。Mac は `Cmd+Shift+Enter`、ほかは `Ctrl+Shift+M`）：そのターミナルのタブで、キーを向けているペイン（ターミナルでも、動画などのペインでも）だけを出し、ほかのペインを隠す。もう一度押すと戻す。shj が動いているかには依らない（#551）。キーを向けているペインは変えない。ペインが 1 つだけなら何もしない。隠したペインのターミナルは止めず（ペインを作り直さず）、戻せば元の状態で出る。隠している間は右上に隠している数を出す（タブにしない）。隠している間にキーを向けるペインが替われば（閉じた・shj がファイルを開いて自分のペインにキーを向けた）、出すペインも替わる。状態は GUI だけが持ち（ワークスペースごと。`kisui serve` には持たせない）、ペインが 1 つになったら忘れる（あとから足したペインが、隠れたまま始まらないように）。ペインを分けるとき・隠れているペインにキーを向けるとき（`a` の Dialog の Enter・`kisui pane focus`）・shj がペインを出したとき（`pane.show`）は先に戻す。`muxBackend` の `hide`・`show`（#553）は `pane.hide`・`pane.show` の通知で同じ状態（`ui/gui/src/features/terminal/controller.ts` の `zoomedWs`）を動かす：`pane.hide` は、頼んだ shj のペイン（`termId`）にキーを向けてから、そのペインだけを出す。
- **ペインの配置（分割の木）**：配置は **Main Window が持つ**（#747。`ui/gui/src/features/terminal/layouts.ts`）。`kisui serve` が決めるのは、タブにどのペインがあるか（`Workspace.terms`・`extras`）だけ。木は、手元の PC の記録（webview の localStorage の `kisui-terminal.paneLayouts`。マシンのつなぎ先 → `workspaceId` → 木）に残す。Window を開き直しても、`kisui serve` を入れ替えても・起動し直しても（ペインの id は変わらない。「ワークスペース」の 9）、同じ配置になる。別の PC からつないだときの配置は、その PC の記録で決まる。葉はペインの id（`terms`・`extras` の id）で `{pane}`、節は分割で `{dir, ratio, a, b}`。`dir: "right"` は右に分ける（`a` が左、`b` が右。Pane border は縦）、`"down"` は下に分ける（`a` が上、`b` が下。Pane border は横）。`ratio` は `a` の割合（0〜1。分けた直後は 0.5。Pane border を動かすと変わる）。ペインは何個でも開ける。ターミナルでないペイン（`extras`）も同じ木に入る。
  - **引き取り**：#747 より前は `kisui serve` が木を持っていた。その木は、引き継ぎ（handover の `handoverWS.layout`）か `workspaces.json` で新しい `kisui serve` に渡り、`kisui serve` は中身を見ずに `Workspace.layout` で Window に渡す（そのような木が無いタブでは省く）。記録の無いタブに初めてつないだときは、これを最初の木にする。記録のペインが 1 つも残っていない（別の id で作り直された）ときも同じ。引き取ったあとは、`Workspace.layout` を読まない。
  - **差し替え**：画面のほかの部分（`group.ts`・Detached Window への中継）は、`Workspace.layout` を読み、`layout.resize`・`layout.swap` を頼む形のまま。`layouts.ts` の `MachineLayouts` が、届いた一覧の `layout` を手元の木に差し替え、`layout.resize`（`{workspaceId, pane, ratio}` → `{ratio}`）・`layout.swap`（`{workspaceId, pane, other}` → `{}`）を手元で済ませる（`kisui serve` には送らない。#747 より前の `kisui serve` にあった同じ名前のメソッドは外した）。Detached Window の画面からの頼みも、Main Window の中継を通ってここに届くので、木を変えるのは Main Window だけ。
  - **足したペインの場所**：ペインを足すのは `kisui serve`（`term.create`・`kisui pane split`・動画などのペイン・shj が開いたペイン）で、頼まれた場所を `Workspace.places`（ペインの id → `{target, dir}` か `{replaces}`）で伝える。Window は、手元の木に無いペインを、`{target, dir}` ならペイン `target` を `dir` の向きに分けて入れ（`right`・`down` では新しいペインが `b`、`left`・`up` では新しいペインが `a` で今のペインが `b`。木の節の `dir` は `right` か `down` のまま変わらない）、`{replaces}` ならペイン `replaces` と同じ場所で入れ替える（動画などのペインを同じ種類で開き直したとき）。場所の決まっていないペイン・相手がもう無いペインは、木の最後のペインを、深さが偶数なら右、奇数なら下に分けて入れる。`places` は、手元の木にもう入っているペインには使わない。
  - **前の版の `kisui serve`**（`places` を送らず、自分の木を `Workspace.layout` で送り続ける。リモートの `kisui serve` を新しい版に切り替えられなかったときなど）：Window は、その木でのきょうだいのペインを、分けた相手と見る。
  - **Window がつながっていないとき**：ペインの並びは Window が持つので、`kisui pane split`・`kisui open`・shj のペインを足す頼みは、ペインを作らずに断る（`kisui pane` の理由は `no-window`）。
  - **断る**：分けた後のペインが最小の大きさ（`minSplitCols` = 20 列、`minSplitRows` = 5 行。`core/server/place.go`）を下回る分割は、`kisui serve` が `busy` で断る。ペインの大きさは、`kisui serve` が持つターミナルの `cols`・`rows` で見る（`term.resize` で GUI が知らせたもの）。ターミナルでないペインは大きさを持たないので、断らない。 場所の決まっていないペイン（`kisui open`・shj のペイン）は、タブのどのペインも右にも下にも分けられないときだけ断る。Window は、自動の場所（最後のペイン）が小さすぎれば、分けられるペインのうち一番大きいものを分ける。
  - **Pane border を動かす**：Pane border は割合を持つ節で、節の B 側の左上の葉のペイン id で指す（木のどの葉も、ちょうど 1 つの節の「B 側の左上」になるので一意で、ほかのペインを分けても変わらない）。両側が最小の大きさを下回らない範囲に収め（ペインの大きさはターミナルの列・行の和で見る。大きさの分からないペインがある Pane border は 0.05〜0.95）、0.1% の細かさに丸める。ドラッグの間はすぐ画面に出し、記録に書くのは 50 ミリ秒ごとにまとめる。
  - **入れ替える**：木の中の 2 つの葉の場所を入れ替える。節の向きと割合は場所のまま変えない（同じ位置は同じ大きさで残る）。`terms` の並び（作った順）は変わらない。隣のペインは描かれる位置で決める（`grid.ts` の `neighbor`。ターミナルのタブの Dialog（リーダーの `a`）の `H` `J` `K` `L`）。
  - **閉じる**：ペインが無くなったら（`term.close`・`extra.close`・シェルの終了・shj の終了）、木からその葉を外し、きょうだいが親の場所を埋める（`grid.ts` の `reconcileLayout`）。タブが一覧から消えたら、その木の記録も消す。つながっていないマシンの記録は残す。

### ワークスペース

**#231 以降、「ワークスペース」は 2 つある。** 画面（サイドバー）が「ワークスペース」と呼ぶのは、**手元の GUI が持つ GUI のワークスペース**で、マシンをまたいで、ターミナルのタブとブラウザのタブを束ねる。この節が以降に書く、`kisui serve` が持つ「ワークスペース」（ターミナルのペイン・フォルダ・名前を持つもの。約束の `workspace.*`）は、画面では **ターミナルのタブ** 1 つになる。約束（`docs/protocol.md`）と `kisui serve` は変わらない。

GUI のワークスペース（`ui/gui/src/features/workspaces/model.ts`）：

- **覚えるもの**：名前、サイドバーでの並び順、中のタブ（どのマシンのどのターミナルのタブか。どのブラウザのタブか）とその並び順、最後に使っていたターミナルのタブ。webview の localStorage（`kisui-terminal.guiWorkspaces`）に覚え、再起動しても残る。ブラウザのタブの中身（URL・題・表示の大きさ）は、これまでどおり殻がデータのフォルダの `browser-tabs.json` に覚える。ブラウザのタブにつけた名前は、GUI のワークスペースの記録が持つ。
- **名前**：付けていなければ「ws1」「ws2」のような番号の名前。番号は作ったときに空いている一番小さい番号で、閉じるまで変えず、全部のマシンで通しの番号にする。名前を付けたらその名前を出し、空にすると番号の名前に戻る。フォルダから自動で名前は作らない。
- **ターミナルのタブ**：1 つのタブがペインのグリッド 1 つ（1 つ以上のターミナルと、動画などのペイン）を持つ。ペインはどれも同じ扱い（#552）。`shj` との連携はペインごと（#551。下の「ペインの shj」）。フォルダは、タブの中のフォーカスしているペインのもの（#550）。タブの名前は、`workspace.rename` で付けた名前（無ければフォルダの名前。フォーカスを移すと替わる）。タブの行には、フォルダの行も git の行も出さない（#550・#564。フォルダはツールチップで見られる。行は名前の 1 行だけ）。ワークスペースは、ターミナルのタブを持たなくてもよい（ブラウザのタブだけのもの #257、タブが 1 つも無い空のもの #307）。
- **合わせ方**（`reconcile`）：つながって一覧が分かっているマシンの一覧を見て、一覧に無いターミナルのタブ（閉じられたもの）は外し、どこにも入っていないターミナルのタブ（記録が消えた・別の PC の GUI が作った・この変更の前から開いていた）は、1 つにつき新しいワークスペースを 1 つ作って入れる（この変更の前のサイドバーの並び順の記録 `kisui-terminal.workspaceOrder` があれば、その順に並べる）。つながっていないマシンのタブは並びに残し、薄く出し（マシンの丸は「切れている」色）、選ぶとつなぎ直す案内を出す。つながれば元に戻る。ブラウザのタブは、どのワークスペースにも入っていなければ、開いたときのターミナルのタブがあるワークスペースに入れる。タブが 1 つも無くなったワークスペースも外さず、空のワークスペースとして残す（#307。名前・id・並び順を保ち、記録にも残す）。ワークスペースを並びから外すのは、ワークスペースを閉じる操作だけ。
- **閉じる**：ワークスペースの [×]・Workspace switcher の `x`（`y` / `n` で確かめてから）は、中のターミナルのタブ（`workspace.close`）を 1 つずつ閉じ、ブラウザのタブも閉じ、最後にワークスペースを並びと記録から外す（空のワークスペースは、これだけをする）。プログラムが動いているタブがあれば確認の Dialog を出し、「終わらせて閉じる」で残りを続ける。つながっていないマシンのタブは、閉じられないので記録から外すだけにする（マシン側のワークスペースは残り、つながったら新しいワークスペースとして戻る）。
- **ブラウザのタブ**：GUI のワークスペースに属し、マシンは出さない（ページを表示するのは手元の PC。別のマシンの `localhost` を中継する仕組みは、開いたときのターミナルのタブのマシンで、これまでどおり）。
- **並び**：ターミナルのタブとブラウザのタブは、種類で分けず、開いた順の 1 つの並び。タブを選ぶと、グリッドの場所すべてがそのタブになる。
- **空のワークスペース**（#307）：最後のタブを閉じても（Workspace switcher の `x`・タブの行の ×・シェルの `exit`・ほかの GUI から閉じた）、ワークスペースは残り、GUI はそこに留まる。選んでいる間は、右のペインにタブが無いことと、タブを足す・閉じるキーを出す。ほかのワークスペースのターミナルは出さず、キーもペインの操作も送らない。
- **今いるワークスペース**（#307）：GUI は、今いる GUI のワークスペースの id を 1 つの値で持ち、今いるワークスペースはこれだけで決まる。GUI のフォーカス（右のペインに出すターミナルのタブ。ツリー・CHANGES もこのタブのもの）は、今いるワークスペースで最後に使ったターミナルのタブ（記録の `term`）から求め、ターミナルのタブを持たないワークスペースでは無い。今いるワークスペースが変わるのは、ユーザーが移ったとき（ターミナルのタブへは `workspace.focus` が受け付けられたあと）と、今いるワークスペースを閉じたとき（隣へ）・無いとき（起動した直後。shj のフォーカスのタブを持つワークスペースへ）だけ。タブを閉じても、shj のフォーカスが変わっても移らない。最後に使ったターミナルのタブを閉じたら、その隣のターミナルのタブが最後に使ったものになる。GUI のフォーカスが変わったら、そのマシンの shj にも `workspace.focus` で伝える（ファイルや CHANGES の操作が、そのワークスペースのものとして受け付けられるように）。

以下は、`kisui serve` が持つワークスペース（画面ではターミナルのタブ）の決まりである。

**ワークスペースは作業の単位で、フォルダとは 1 対 1 ではない。** 同じフォルダを指すワークスペースが 2 つ以上あってよい。ワークスペースは `workspace.create` で作り、`workspace.close`（GUI の [×]）か、最後のターミナルのシェルが終わったとき（11）に消える。フォルダは、ワークスペースの値としては持たず、フォーカスしているペインのシェルの cwd から、使うときに求める（#550。下の「フォーカスしているペイン」）。

用語：

- **マシン**：サイドバーの見出し 1 つ。「ローカル」と、ユーザーが足した ssh の行き先（総称は「マシン」。「ホスト」とは呼ばない。ローカル以外は「リモート」）。
- **ワークスペース**：作業の単位。サイドバーでは帯 1 本で見せる（「帯」は見た目の呼び名で、仕様ではワークスペースと呼ぶ）。
- **ターミナル**：ワークスペースごとに 1 つ以上（「ターミナル」の節）。どれも同じ扱いで、特別な 1 つは無い。

決めたこと（番号は #445 で決めた順）：

1. **フォルダと 1 対 1 ではない**。同じフォルダを指すワークスペースが 2 つ以上あってよい。`workspaceId` はフォルダのパスから作らず、shj が作るときに振る不透明な文字列（保存して次の起動でも同じ値を使う）。
2. **[+] で作る**：マシンの見出しの [+] を押すと、ワークスペースがすぐできる（`workspace.create`）。最初のターミナルは、そのマシンの `~/.config/kisui-terminal/` の `config.toml` と `config.local.toml` の `[server] start_dir` で始まる（書いていなければ `~`。書いたフォルダが無ければ設定ファイルの間違い。17 と同じ扱い）。キーはそのターミナルに向く。フォルダは `start_dir` から決まる（`~` で始まれば `~`、5）。`folder` が `null`（フォルダ未定）になるのは、`start_dir` が絶対パスでないときだけで、いまは起きない（ペインの側は `null` も受ける）。フォルダを選ぶ Dialog は作らない（`cd` や zoxide の `z` で移ればよい）。
3. **フォルダは、フォーカスしているペインの cwd から求める**（#550）。決め方は下の「フォーカスしているペイン」「フォルダの決め方」。同じフォルダの中での `cd`（`cd src` など）では何も起きない。
4. **`cd` はプロジェクトの切り替え**：フォーカスしているペインが別のフォルダへ `cd` したら、そのワークスペースのフォルダがそこに切り替わる（新しいワークスペースは増えない。`workspace.changed` の `updated` で `folder` が変わる）。
   - 行き先のフォルダを指すワークスペースがすでにあっても、まとめない（同じフォルダのワークスペースが 2 つになる）。
   - ほかのペインはそのまま残す（元のフォルダにいたまま、そのワークスペースに属する。勝手に止めない、`cd` を打ち込まない）。
5. **`cd ~` と `cd /`（ホームと `/` そのもの）でも切り替わる**。4 と同じで、フォルダが `~` や `/` になる（`kind` は `cwd`。`~` に `.git` があっても `git` にはしない）。
6. **フォーカスしていないペインの `cd` は、フォルダを変えない**。そのペインにフォーカスを移したときに、そのペインのフォルダに切り替わる。
7. **[×] で閉じる**（`workspace.close`）：そのワークスペースのターミナルを全部終わらせる。プログラムが動いているターミナルがあれば `busy` で断り、GUI は「動いているプログラムを終わらせますか」と確認を出してから `force: true` で送り直す。ワークスペースが消えるのは、[×] と、最後のターミナルが閉じたとき（閉じた・シェルが終わった。11）だけ。
8. （#557 で要らなくなった）同じファイルを複数のワークスペースで開いたときのバッファの共有は、`kisui serve` が `core` を持たなくなったので無い。別々の `shj` が同じファイルを開いたときは、ファイルの変更を検知して読み直す TUI の仕組みに任せる。
9. **`kisui serve` が止まったあと**（7 日の idle 停止・`server.shutdown`）：ワークスペースの一覧（`workspaceId` と、ターミナルのペインそれぞれの最後の cwd・フォーカスしていたペイン。GUI が `gws.set` で知らせた GUI のワークスペースも。#502）をそのマシンのファイルに保存しておき、次に起動したときに作り直す。ペインそれぞれで、最後の cwd（プロジェクトの根ではなく、いたフォルダ）から、GUI が最後に渡したシェル（覚えていれば。#485。無ければそのマシンの既定）を始める（#550）。ペインの id（`termId`）は、保存したときと同じにするので、Window が持つ配置（「ペインの配置」）のとおりに並ぶ（#747。使えない形・重なっている id だけは、保存したどの番号よりも後の番号を振る）。ペインの中で動いていたプログラムは戻らない（コマンドを動かしていたペインも、シェルになる）。保存していた cwd のフォルダがもう無ければ、そのペインは `start_dir` で始める（ワークスペースもペインも消さない）。保存しないのは、ターミナルでないペイン（動画など）、shj が開いたペイン（shj と一緒に閉じるもの）。シェルが終わったペインは、serve が閉じるので一覧に無い（コマンドが終わって残したペインは保存し、作り直すとシェルになる）。ワークスペースのフォルダは保存しない（フォーカスしていたペインの cwd から求まる）。ファイルの形は `{version: 2, workspaces: [{id, panes: [{id, cwd}], layout?, focus?, label?, shell?, gws?, gwsName?}]}` で、`panes` はターミナルのペイン（作った順）、`panes` の `id` は保存したときのペインの id（`layout` の葉と `focus` が指す）。#550 より前の形（`version: 1`。`panes` の代わりにワークスペースの `folder`）も読み、そのフォルダでペイン 1 つを始める（次に保存するときに、版 2 で書く）。版 2 のファイルを #550 より前の serve は読めない（読めないファイルは、ワークスペースを戻さずに起動する。今までの決まり）。serve を止めている途中（シェルを終わらせている間）は書かない（終わったペインを外した一覧で上書きしないため）。保存先は `$XDG_STATE_HOME/shijimi-editor/workspaces.json`（`serve.log` と同じ場所。nightly は別。実装は #450）。
10. **ターミナルの形**（「ターミナル」の節）：ワークスペースごとに、1 つ以上のターミナル（上限なし。どれも同じ扱い）。右のペインに並べるのは、フォーカスしているワークスペースのターミナル。
11. **ターミナルのシェルが終わったら**（`exit`・Ctrl+D・シェルが殺された。#453）、serve が次のどちらかをする。どのターミナルでも同じ（#552。それより前は、ワークスペースの最初のターミナルを「プライマリターミナル」と呼んで区別し、プライマリは閉じられず、プライマリのシェルが終わると、分割したターミナルの 1 つをプライマリに昇格させていた。この区別と昇格は無くした）。GUI は「Enter で作り直す」を出さず、Enter も待たない。`term.close`・`kisui pane close` で閉じたときも、同じ 2 つのどちらかになる。
    - **同じワークスペースにほかのターミナルがあるとき**：終わったペインだけを閉じる（`workspace.changed` で `terms` から消える）。ワークスペースは残る。ほかのペインで連携している shj は、そのまま連携し続ける（連携はペインごと。#551）。終わったペインの shj が開いたペインは、その shj と一緒に閉じる。
    - **最後のターミナルだったとき**：ワークスペースを閉じる（`workspace.close` と同じ。ターミナルでないペイン（動画など）が残っていても閉じる：フォルダも、新しいシェルを始める場所も、ターミナルのペインから求めるので、ターミナルの無いワークスペースは作らない。`workspace.changed` の `removed`。画面ではターミナルのタブが閉じる）。GUI がつながっていない間に終わっても閉じるので、つなぎ直した GUI にも、起動し直した serve（9 の `workspaces.json`）にも、終わったタブは戻らない。GUI のワークスペースは、最後のタブが閉じても残る（上の「空のワークスペース」）。
    - **閉じないとき**：serve を止めるとき（9。serve が終わらせたシェル）と、`kisui pane open` のコマンド（`workspace.create` の `argv`）が終わったとき。コマンドのペインは出力と一緒に残り、GUI は「Enter でシェルを開く」を出して、Enter でそのペインの最後の cwd（そのフォルダがもう無ければ `start_dir`）でシェルを始める（`term.restart`）。そのシェルが終われば、上の決まりで閉じる。残すかどうかは、ペインごとの印（`terminal.keepOnExit`。「ターミナル」の節の「残すペイン」）で決める。`kisui pane split` のコマンドのペインには印が無く、終わればシェルと同じに閉じる。残したペインも 1 つのターミナルとして数える（ほかのターミナルが全部閉じても、ワークスペースは残る）。
    - 理由は「5. 決めたことと理由」の「ワークスペースの消え方」。
12. **リモートを足す**：サイドバーの一番下は「+ リモートを足す」（herdr の `machine add` のような形）。カードの Dialog で ssh の行き先（`~/.ssh/config` の候補）と名前（空なら ssh の行き先）を入れる。足すときに ssh でつなぎ（「ssh 越しに shj を起動する」）、`shj` が無ければ確認してから送り、`kisui serve` を起動できたらマシンを保存して見出しを出す。つなげなければ理由を出して保存しない（実装は #451）。マシンの一覧は GUI の側（手元）が持つ。shj のプロトコルには出ない。保存する先は手元の `config.local.toml` の `[[gui.machines]]`（#484。殻の `config_list.rs` が書く。`config.toml` には書かない）。#484 より前は webview の localStorage（`shijimi-editor.machines`）に記録していて、その記録は #484 の版を初めて起動したときに `config.local.toml` に移す（`ui/gui/src/features/sessions/moveRecords.ts`。設定ファイルに同じ ssh の行き先か同じ名前のマシンがある記録は移さない。移したあとは読まないが、消しはしない）。
13. **サイドバーに出るマシン**は「ローカル」と足したマシンだけ。`~/.ssh/config` のホストを全部並べない（候補に出すだけ）。
14. **マシンの見出しを右クリック**して「名前を変える」「外す」。外しても、そのマシンの `kisui serve` は止めない。どちらも `config.local.toml` の項目を書き換える。
15. **既定のマシン**：手元（GUI を動かしているマシン）の `~/.config/kisui-terminal/` の `config.toml` か `config.local.toml` の `[[gui.machines]]` に書ける（2 つのファイルの一覧は、ssh の行き先ごとに重ねる。同じ行き先のマシンは `config.local.toml` の 1 件に丸ごと代わり、片方にしかないマシンはどちらも残る。`config.local.toml` の空の一覧は何も消さず、`config.toml` のマシンを `config.local.toml` から消す書き方は無い。重ねたあとに名前が重なれば間違い。shijimi-editor の設定は読まない）。`config.toml` にだけ書いたマシンは、GUI の「外す」「名前を変える」では変えられない（`config.toml` を直す。実装は #453）。`config.local.toml` のマシンは、手で書いたものも GUI で変えられる（#484）。`config.toml` にもあるマシンを外すと、`config.toml` のものに戻る。項目には `start_dir` と `shell`（そのマシンの新しいターミナルが始まるフォルダとシェル。#485。「ターミナル」の「Window が決める、始めるフォルダとシェル」）も書ける。GUI では、マシンのダイアログの `t` で入れる（`config.local.toml` のマシンだけ。「ローカル」の分は `[server]` に書く）。

    ```toml
    [[gui.machines]]
    ssh = "dev-vm"     # ssh の行き先
    name = "dev"       # サイドバーに出す名前。省くと ssh の行き先
    ```

16. **総称は「マシン」**（「ホスト」ではない）。「ローカル」もマシンの 1 つで、ほかは必ずリモート。足すボタンと Dialog は「リモートを足す」（#530）。
17. **設定ファイルに間違いがあれば起動しない**：TOML の書き方、知らない項目、型の違いが 1 つでもあれば、エディタも GUI も起動せず、ファイルの場所・行・理由を出す（実装は #446）。`start_dir` のフォルダが無い、`on-switch` が無い、も間違いに入る。
18. **名前の無いファイルは作れない**：TUI と GUI の `:new`（`:n`）は名前が必須（例：`:new foo.go`。実装は #447）。

フォーカスしているペイン（#550。`core/server/focus.go`）：

- **知らせ方**：GUI は、ターミナルのタブ（serve のワークスペース）ごとに、キーを向けているペインを `pane.focus` `{workspaceId, pane}` で知らせる（下の表）。知らせるのは、キーを向けるペインが替わるたび（押した・キーで移った・分けた・閉じて隣へ移った・`kisui pane focus`）と、serve の一覧（`Workspace.focused`）が GUI のものと食い違っていると分かったとき。画面に出していないタブの分も知らせる（タブごとに、最後にキーを向けていたペインがある）。実装は `ui/gui/src/features/terminal/group.ts` の `tellFocus`。
- **覚え方**：serve はワークスペースごとに覚え、`Workspace.focused` で返す。引き継ぎ（`handoverWS.focus`・`focusTerm`）と保存（`workspaces.json` の `focus`）でも残す。そのペインが無くなったら忘れる。GUI は、ワークスペースを初めて知ったとき（起動した・つないだ・別の GUI から替わった）、`Workspace.focused` があれば、そのペインにキーを向けて始める（無ければ最初のターミナル）。だから、GUI を開き直しても、フォルダとキーの向きは食い違わない。
- **ターミナルでないペイン**（動画など）は cwd を持たない。そこにフォーカスしている間は、その前にフォーカスしていたターミナルのペインの cwd を使う（serve は、知らされたペイン `focus` と、最後にフォーカスしていたターミナルのペイン `focusTerm` を別に覚える）。shj が開かせたペイン（動画・画像・PDF）なら、その shj が動いているペインの cwd を使う（`focusTerm` をそのペインにする。開いた shj の連携に属する。#551）。
- **まだ知らされていないとき**（つないだ直後・`pane.focus` を知らない古い GUI・フォーカスしていたペインが閉じた直後）：最初に作ったターミナルのペイン（`terms` の 1 つ目）を使う。
- **使う所**：フォルダ（下の「フォルダの決め方」）と、サイドバーが相手にする shj（`Workspace.primaryShj`。下の「ペインの shj」。#551）と、頼んだペインが分からないときに新しいシェルを始めるフォルダ（「ターミナル」の「始めるフォルダ」）、ツリーの「ここへ移動」を打つペイン（`term.cd` の `workspaceId`）。
- **フォルダは値として持たない**：serve は、ワークスペースのフォルダを覚えない。ペインごとのシェルの cwd だけを持ち、一覧を作り直すたび（1 秒に 1 回の見回り・`pane.focus`・ペインの増減）に、フォーカスしているペインの cwd から求める。ツリーや git の印の要求（`tree.*`・`git.status`・`shj.open`）は、最後に `workspace.changed`（か `workspace.list`）で知らせたフォルダを基準にする（GUI が送る相対パスは、知らされたフォルダからのものなので）。
- **切り替わるもの**：フォーカスを移すと、File tree の根・git の印・CHANGES のパスの基準・帯のブランチ名・名前を付けていないワークスペースとタブの名前（`kisui pane list` の `tabName` も）が、移った先のペインのものになる。GUI は、`folder` が替わったワークスペースのツリーを捨てて取り直す（開いていたフォルダの開閉は残らない）。serve は、ツリーの見張りと git の印の、前のフォルダの結果を捨てる（前のフォルダとの差を `tree.changed`・`git.changed` で送らない）。CHANGES の中身と、ツリーから開くファイルの相手（`primaryShj`）も、移った先のペインの shj になる（#551。フォルダと同じ `workspace.changed` で切り替わる）。ただし、移った先のペインに shj がいなければ（シェルだけのペイン・エージェントのペイン）、`primaryShj` は前の shj のままで、フォルダもその shj のペインのものになる（下の「ペインの shj」。#578）。

フォルダの決め方（shj が行う。フォーカスしているペインが対象）：

1. フォーカスしているペインのシェルのプロセスの cwd を OS から読む（Linux は `/proc/<pid>/cwd`、macOS は `proc_pidinfo` の `PROC_PIDVNODEPATHINFO`）。フォアグラウンドのジョブの cwd ではなく、シェルの pid の cwd を使う。cwd は、どのペインの分も読んで覚える（フォーカスを移したときにすぐ使い、保存にも使う）。
2. cwd から親へたどり、最初に `.git`（フォルダでもファイルでもよい。git worktree は `.git` ファイル）か `.shijimi-editor/` があるフォルダをフォルダにする（`kind` は `git` / `shijimi`）。
3. 目印が無ければ cwd そのものをフォルダにする（`kind: "cwd"`）。
4. cwd が `~` か `/` そのものなら、目印は探さず、cwd そのものをフォルダにする（`kind: "cwd"`、5）。たどる途中で `~` や `/` に着いても、そこはフォルダにしない（`~/memo` に目印が無く `~` に `.git` があっても、フォルダは `~/memo`）。
5. 読むのは 1 秒に 1 回と、`pane.focus` を受けたとき（移った先のペインの分）。フォルダが変わったときだけ通知する。目印は求めるたびに探すので、`git init` したあとは、`cd` しなくても次の見回りで `kind` が `git` になる。（OSC 7 などシェルからの通知を足すのは、1 秒の遅れが気になってからにする）

`kisui serve` は `core` を持たない。フォルダが切り替わっても、`kisui serve` は一覧のフォルダを書き換えるだけで、編集中のファイルには触らない（編集はペインの中の `shj` が行う）。

| メソッド | 向き | パラメータ → 結果 |
| --- | --- | --- |
| `workspace.list` | → shj | `{}` → `{workspaces: [Workspace], focus}`。`Workspace` は `{id, folder: path\|null, kind: "git"\|"shijimi"\|"cwd"\|null, name: string\|null, branch?, sha?, terms: [termId], primaryShj}`。`folder` が `null`（`kind` も `null`）なのはフォルダ未定のあいだ。`name` はフォルダ未定なら `null`（GUI は「（フォルダ未定）」と出す）。`sha` は HEAD のコミットの先頭 7 文字で、`.git` から読む（GUI は帯に「ブランチ名 (sha)」と出す。detached HEAD では `branch` が無く `sha` だけ。`kind` が `"git"` でないとき・読めないときは省く。古い serve は送らない）。`folder`・`kind`・`name`・`branch`・`sha` は、フォーカスしているペインの cwd から求めたもの（上の「フォーカスしているペイン」）。`focused` は GUI が最後に `pane.focus` で知らせたペインの id（知らされていない・そのペインがもう無いときは省く。古い serve は送らない）。`terms` はターミナルのペインの全部（作った順。1 つ以上。どれも同じ扱いで、特別な 1 つは無い。#552 より前（protocol 4）は、最初のターミナルを `primary` に入れ、`terms` はそのほかだった）。`primaryShj` は、サイドバーが相手にする shj（下の「ペインの shj」。`{pane, socket, pid, file?, diff?}`）で、無ければ `null`。`places` は足したペインの場所、`layout` は前の版が残した分割の木（どちらも、無ければ省く。下の「ペインの配置」）。`extras` は下の「ターミナルでないペイン」の `[{id, kind, path, mime, size}]`（無ければ `[]`。並びは開いた順で、GUI はターミナルの後ろに並べる）。以前あった `files`（開いているファイル）は #557 で外した |
| `workspace.create` | → shj | `{from?: workspaceId, dir?: string, startDir?: string, shell?: string}` → `{id, termId}`。ワークスペースを作り、最初のターミナルを、ワークスペース `from` のフォーカスしているペインのシェルの cwd で始める（#550。GUI が、今のタブから新しいタブを作るとき（コマンド `tab.new`）に、今のタブの id を送る。serve はそのシェルの cwd を読み直す）。`from` が無い・そのワークスペースが無い・cwd のフォルダが無いときは `dir`（絶対パスのフォルダ。`from` を知らない #550 より前の serve は `from` を無視して `dir` を使うので、GUI は今のタブのフォルダを `dir` に入れて両方送る）。`dir` も無い・絶対パスでない・フォルダでないときは `start_dir`（`dir` を知らない古い `kisui serve` も無視して `start_dir`）。`termId` はそのターミナル。作ったワークスペースにはフォーカスしない（GUI が `workspace.focus` を送る）。`kisui pane open`（#343）のときは `{dir, argv?, env?, name}` を送る：`argv` はそのターミナルでシェルの代わりに動かすコマンド（最初の語は絶対パス。このペインには残す印が付き、終わってもペインは残り、`term.restart` でシェルを始められる。「ターミナル」の節の「残すペイン」）、`env` はその環境変数（`"NAME=value"`）、`name` はそのペインの名前（`kisui pane title` の決まり。ほかのペインと重なれば、ワークスペースを作らずに `busy` で断る。正しくない `argv`・`env`・`name` は `invalid_params`）。`argv`・`env`・`name` を受けるのは `capabilities` に `workspace.create.command` がある serve だけ（古い serve は無視してシェルを始めるので、GUI は確かめてから送る）。`startDir`・`shell` は、GUI が手元の設定から渡す、そのマシンの始めのフォルダとシェル（「ターミナル」の「Window が決める、始めるフォルダとシェル」。#485）：`startDir` は `dir` が無い・使えないときに始めるフォルダ（`~` と `~/x` はそのマシンのホーム。これも使えなければ `start_dir`）、`shell` はそのターミナルのシェル（実行できなければ、ワークスペースを作らずに `invalid_params`。`data` は `{reason: "shell", shell}`）。`argv` があるときも `shell` は覚え、`term.restart` のシェルに使う。受けるのは `capabilities` に `workspace.create.shell` がある serve だけ（古い serve は無視するので、GUI は送らない）。Workspace context のメモを書くとき・`shj --preview` でプレビューするとき（#612）は、`argv` に `closeOnExit: true` を足す：そのコマンドのペインには残す印を付けず、シェルと同じに、終われば閉じる（最後のペインならタブも閉じ、GUI は書く前に出していたタブへ戻る。`features/workspaces/tabs/controller.ts` の `newCommandTabAt`）。受けるのは `capabilities` に `workspace.create.closeOnExit` がある serve だけ（古い serve は無視してペインを残すだけなので、GUI は印が無ければ送らない）。`[gui.context] preview` のコマンドには付けない（出力を読めるように残す）。Workspace context のパスを開くとき（#607）は `{dir, requireDir: true}` を送る：`dir` のフォルダでだけ始め、使えなければ、ほかのフォルダでは始めずに断る（「ターミナル」の「フォルダの順」の下の「`requireDir`」）。受けるのは `capabilities` に `workspace.create.requireDir` がある serve だけ（古い serve は無視して `start_dir` で始めるので、GUI は確かめてから送る） |
| `workspace.close` | → shj | `{id, force?: bool}` → `{}`。ターミナルを全部終わらせてワークスペースを消す。プログラムが動いているターミナルがあれば、`force` が無い限り `busy` で断る（何も閉じない。GUI は確認を出してから `force: true` で送り直す）。`busy` の `data` は `{reason: "running"}` |
| `workspace.changed` | ← GUI | 通知 `{added?: [Workspace], removed?: [id], updated?: [Workspace]}`。ワークスペースが増えた / 減った / 中身（`folder`、ターミナルの増減、ブランチ、`primaryShj`）が変わった。`workspace.create`・`workspace.close` を送った GUI にも届く（返事より先に来ることがある） |
| `workspace.focus` | → shj | `{id}` → `{rev}`。フォーカスを移す（GUI のフォーカスは 1 つで、`workspace.list` の `focus` で分かる）。ワークスペースの中のどのペインにフォーカスしているかは、これではなく `pane.focus` で知らせる |
| `pane.focus` | → shj | `{workspaceId, pane}` → `{}`。ワークスペースの中で、フォーカスしている（キーを向けている）ペインを知らせる（#550。上の「フォーカスしているペイン」）。`pane` は `terms`・`extras` の id（ターミナルでも、ターミナルでないペインでも）。serve はワークスペースごとに覚え、`pane` がターミナルなら、フォルダをそのペインの cwd から求め直す（替われば、返事より先に `workspace.changed` が届く）。ワークスペースが無い・`pane` がそのワークスペースのペインでなければ `not_found`、欠けたパラメータは `invalid_params`。`workspace.focus`（serve 全体で 1 つの、ワークスペースの単位のフォーカス）とは別で、フォーカスしていないワークスペースの分も受ける。受けるのは `capabilities` に `pane.focus` がある serve だけ（GUI は、この印の無い serve には送らない） |
| `pane.cwd` | → shj | `{workspaceId, pane?}` → `{cwd}`。ペイン `pane`（ターミナル）のシェルの、今の作業ディレクトリを答える（#610。serve が OS から読み直す。シェルが動いているのに読めなければ、前に読めた値では答えずに `not_found`。コマンドが終わっても残したペインは、最後の値）。GUI が、今のペインの作業ディレクトリを Workspace context に登録するときに聞く（`Workspace.folder` はプロジェクトの根、`term.list` の `cwd` は見回りで読んだ値なので、登録する値は頼んだときに読み直す）。`pane` を省くと、フォーカスしているターミナルのペイン（「フォーカスしているペイン」）。頼んだペインのほかのペインの値では答えない：ワークスペースが無い・`pane` がそのワークスペースのターミナルでない・作業ディレクトリが分からなければ `not_found`、`workspaceId` が無ければ `invalid_params`。答えは、GUI が外から来た値として確かめる（絶対パス・制御文字・長さ）。受けるのは `capabilities` に `pane.cwd` がある serve だけ（GUI は、この印の無い serve には送らず、登録せずに理由を出す） |
| `workspace.rename` | → shj | `{id, name}` → `{}`。ワークスペースにユーザーの名前をつける。`name` は前後の空白を落とし、空なら名前を外して自動の名前（`name`）に戻す。長さは 100 文字まで、改行などの制御文字は使えず、断られたら `invalid_params`（`kisui pane title` と同じ決まり）。`id` が無ければ `not_found`。断られたときの `invalid_params` の `data` は、長すぎれば `{reason: "too_long", max: 100}`、制御文字があれば `{reason: "control_character"}`（GUI はこれで文を言い換える。`workspace.close` の `busy` の `data` と同じ書き方）。名前は `Workspace.label` に入り（つけていなければ省く）、GUI は帯の名前に `name` の代わりに出す。`kisui serve` が持ち、`workspaces.json`（`label`。無ければ省くので `version` は上げない）と serve の入れ替え（`handoverWS.label`）で残る。変わると `workspace.changed` の `updated` で全部の GUI に届く |

- `rev` はサーバー全体で 1 つの数にする（ワークスペースを移しても増え続ける）。
- **前の設計から消すもの**：`term.cwd`（フォルダが変わったことは `workspace.changed` の `folder` で分かる。分割したターミナルの cwd は GUI は要らない）と `workspace.close_files`（ワークスペースは [×] でしか消えず、ファイルだけ閉じる操作は作らない）。`workspaceId` を `null` にして「ワークスペースに属さない」を表すこともしない（どのターミナルもどれかのワークスペースに属する）。
- 空きの扱い：ワークスペースが 1 つも無いとき、GUI は何も出さずに [+] を待つ。ワークスペースを自動では作らない。

#### ペインの shj

（`Workspace.primaryShj`・`SHIJIMI_GUI_PRIMARY`・`serve-primary.rpc`・`PrimaryHello` などの名前の「primary」は、連携がワークスペースに 1 つだった #551 より前の名前が、shj との約束（`docs/protocol.md`）に残っているもの。ペインの区別は表さない。）

通信の版と、版を上げる決まりは [protocol.md](protocol.md)。名乗りの `{termId, socket, pid}` には `protocol`（版。無ければ 0）が付き、`kisui serve` が受けない版なら `{ok: false, code: "version", min, max}` で断る。

GUI はターミナルのマルチプレクサで、編集はペイン（ターミナル）の中で TUI の `shj` を動かして行う。`kisui serve` は、名乗りが通った shj を**ペインごと**に覚える（連携。1 つのペインに 1 つまで。1 つのワークスペースで 2 つ以上の shj が同時に連携してよい）。

- **GUI に知らせる shj（サイドバーが相手にする shj）**：`Workspace.primaryShj`（`{pane, socket, pid, file?, diff?}`。無ければ `null`）は、**サイドバーが相手にする shj**。ふだんは、フォーカスしているペインの shj で、フォルダを求めるのと同じ 1 つのターミナルのペイン（上の「フォーカスしているペイン」の `focusSource`）から求める：そのペインの中で動いている shj、無ければ、そのペインを端末のコマンドで開いた shj（shj が開いたペインは、開いた shj の連携に属する）。shj が開かせたターミナルでないペイン（動画・画像・PDF）にフォーカスしている間は、その shj が動いているペインを元にする（フォルダも）。どちらも無ければ（shj のいないペインにフォーカスしている）、最後に `primaryShj` にした shj のまま。その shj が終わっていれば、このワークスペースのほかの shj（いちばん前に名乗ったもの）。このとき、フォルダもその shj が動いているペインの cwd から求める（ツリーの根と、開く相手の shj がずれないように。#578）。どれも無ければ `null`。最後にした shj は、リンクを向けている shj（下の「同じワークスペースのほかのターミナルから届く」の `relink`）と同じもので、引き継ぎ（`handover` の `linked`）でも残る。`pane` はその shj が動いているペインの `termId`、`socket` はその shj の制御用ソケット（`core/ctl`、`<pid>.sock`）の場所。フォーカスを移す（`pane.focus`）と、フォルダと一緒に切り替わり、`workspace.changed` の `updated` で届く。サイドバーが相手にしていない shj の変化（出しているファイル・差分モードの一覧）は、GUI に知らせない。
- **GUI の側**：サイドバー（File tree・CHANGES）は `primaryShj` が `null` でない間だけ出し、ツリーから開くファイル（`shj.open`）と CHANGES の操作（`shj.diff`・`shj.changesKey`）は、`kisui serve` がその shj に送る。通ったら、GUI はその shj のペイン（`primaryShj.pane`）にキーを向ける。shj のいないペイン（シェルだけのペイン・エージェントのペインなど）にフォーカスしている間も、最後に相手にした shj の File tree と CHANGES を出したままにする（#578）。ペインを出す・隠す、ファイルエクスプローラ・CHANGES にキーを向ける shj の頼みは、今までどおりフォーカスしているペインの shj のものだけを通す（人が打っているペインのキーを奪わない）。ただし、サイドバーから頼んだ（`shj.open`・`shj.diff`・`shj.changesKey`）直後の数秒は、その shj の頼みを、頼みの続き（ツリーで押した動画のペインを出すなど）として通す（`core/server/primary.go` の `faces`・`markAsked`）。
- **古い GUI・古い serve**：項目の名前と形は変えていない（`pane` を足しただけ）。`pane.focus` を送らない GUI（#550 より前）には、配置の最初のターミナルのペインの shj が届く。

- **伝え方**：`kisui serve` は、どのターミナルのシェルにも環境変数 `SHIJIMI_GUI_PRIMARY`（値はそのターミナルの `termId`）を渡す。`workspace.create` のときも `term.restart` のときも、足したターミナル（`term.create`）にも、shj が開いたペインにも。どのペインの shj でも名乗れる（#551）。
- **知らせ方**：TUI の `shj` は起動して制御用ソケットを開いたあと、`SHIJIMI_GUI_PRIMARY` があれば `serve-primary.rpc`（`serve.rpc` と同じディレクトリ・ソケットは 0600、ディレクトリは 0700 で同じユーザーだけ。名前が `.sock` で終わらないのは `serve.rpc` と同じ理由）につなぎ、1 行の JSON `{termId, socket, pid}` を送る。返事は 1 行 `{ok: true}` か `{ok: false, error}`。`ok` のあいだ、つなぎっぱなしにする。
- **終わったことの見分け方**：その接続が切れたら（`shj` が終わった、落ちた、`kill` された）、`kisui serve` はその連携を忘れる（サイドバーが相手にしていた shj だったなら、`primaryShj` は同じワークスペースのほかの shj に替わり、ほかに無ければ `null` になる。#578）。プロセスの生存は調べない（接続が切れるのは OS がプロセスの終わりに閉じるから）。
- **1 つのペインに、最初の 1 つだけ**：`termId` がワークスペースのターミナルで、そのペインにまだ連携している shj が無いときだけ `ok`。すでにあれば（入れ子の `shj` など）、無いターミナルなら、`ok: false`。ほかのペインに shj がいても断らない。さらに `shj` は名乗ったあと（名乗れなかったときも）自分の環境から `SHIJIMI_GUI_PRIMARY` を消すので、その `shj` が起動するものは名乗りに行かない。最初の `shj` が終わったあとは、次に起動した `shj` が名乗れる。
- **名乗らない・断られた `shj`**：断られた `shj`（同じペインの 2 つ目・版が合わない）は名乗れなかったものとして、普通のターミナルで起動したときと同じに動く（ツリーを出す）。単一ファイルのモード（`shj <file>`）の `shj` も制御用ソケットを持たないので名乗らない。
- **ツリーの出し分け（#550）**：名乗りが `ok` だった `shj` は、自分のエクスプローラー（左のペインのファイルツリー）を出さない。エディタが幅を全部使い、`ツリーへ行くはずのフォーカス（`:tree`）はエディタに行き、ツリーは出ない（`Space e` は GUI のファイルエクスプローラに行く。#14）。差分モードの CHANGES も shj の左には出さず、GUI のサイドバーに出す（下の「差分モードの CHANGES」）。連携した `shj` は、そのペインにフォーカスしていてもいなくても、いつもツリーを隠す（名乗りが通ったときに 1 回決める。フォーカスで出し分けない）。名乗れなかった `shj`（名乗りを断られた・`kisui serve` が無い）は今まで通りツリーを出す。GUI のサイドバーは `primaryShj` が `null` でない間だけ、フォーカスしている Workspace band の下にツリーを出す。`null` なら（そのワークスペースで連携している `shj` がいない）帯だけを出す。ツリーでファイルを押したときの動きはここでは変えない。
- **開いているファイルの知らせ方（#551）**：`ok` のあと、`shj` は同じ接続に 1 行ずつ JSON `{file}` を送る（名乗った直後に 1 回と、そのあと出しているファイルが変わるたびに。`file` はフォーカスしているタブのファイル（テキストか画像）の絶対パスで、差分やプレビューで出しているときもそのファイル。タブが無ければ `""`）。`kisui serve` は `primaryShj.file` に入れ（`""` なら省く）、変わると `workspace.changed` の `updated` で届く。読めない行や絶対パスでない `file` は捨てる。
- **ツリーで押したファイルを開く（#551）**：`shj.open` `{workspaceId, path}` → `{}`（→ shj）。`path` はワークスペースのルートからの相対パスで、`file.open` と同じ検査（`denied`・`not_found`・フォルダは `invalid_params`）をしてから、`primaryShj.socket` の制御用ソケットに `{cmd: "open", path: <絶対パス>}` を送る。`open` は `shj diff <path>` と違って差分モードに入らず、`:open` と同じにジャンプ位置を覚えてファイルを開き、キーをエディタに向ける（`path` は絶対パス。相対パスは断る）。ワークスペースに `primaryShj` が無ければ `not_found`。GUI はツリーのファイルの行を押すと `shj.open` を送り、返事が来たらその shj のペイン（`primaryShj.pane`）を active にしてキーを向ける（断られたら、帯を押して移れなかったときと同じ所に理由を出す）。`primaryShj` が無いときはツリーを出さないので、何もしない（以前は `file.open` で GUI のファイルのペインに開いていた。#557 で外した）。ツリーの強調する行は `primaryShj.file`。動画のファイルを押したときの動きは「ターミナルでないペイン（動画。#555）」。
- **差分モードの CHANGES（#19）**：名乗りが `ok` だった `shj` が差分モード（`Space g h`）に入ると、変更したファイルの一覧（CHANGES）を GUI のサイドバーの、ファイルエクスプローラの下に出す。`shj` は自分の左に CHANGES のペインを出さない。差分モードでなければ一覧は出ない。対象は HEAD との差分モードと、PR との差分モード（`Space g p`。#46）。PR モードの一覧は `PrimaryDiff.base: "pr"` で知らせ（無いか知らない値は HEAD）、名乗りの返事に `changesPR: true` を返した `kisui serve` にだけ送る。古い `kisui serve` の `{cmd: "diff"}` は HEAD との比較に切り替えてしまうため、`changesPR` の無い返事なら `shj` は PR モードで今まで通り自分の左に一覧を出す。新しい `kisui serve` が出す `{cmd: "diff"}` は、`shj` が PR モードのままにする（shijimi-editor#615）。サイドバーの見出しは比べている相手を「HEAD」「PR」と出す。右側が HEAD の組み合わせ（PR の base ← HEAD。shijimi-editor#654）は `PrimaryDiff.right: "head"` で知らせ（`base` が `"pr"` のときだけ。無いか知らない値は作業ツリー）、見出しは「PR ← HEAD」と出す。
  - **知らせ方**：開いているファイルの知らせ（`ctl.PrimaryFile`）の `diff`（`ctl.PrimaryDiff`）に入れる。`diff` があるあいだが差分モードで、`diff` が無い行が差分モードの終わり。行はそのときの全体を送る（差分ではない）：`{file, diff?: {files: [{path, status?, added?, deleted?, viewed?, marks?}], selected?, base?, right?}}`。`files` は `shj` が見せる順、`path` は絶対パス（削除されたファイルも）、`status` は `modified`・`added`・`deleted`・`renamed`・`binary`（知らない値は変更として出す）、`viewed` はそのファイルが PR で viewed になっている（#78。`base` が `"pr"` のときだけ入り、無ければ viewed でない。`kisui serve` は HEAD モードの `viewed` を捨てる。`space v` などで変わると、`shj` が一覧を送り直す）、`marks` はエージェントがそのファイルに `shj mark` で付けた Mark（「後で見て」の印）の数（#584。0 なら省く。増えたり消えたりすると、`shj` が一覧を送り直す）、`selected` は `shj` が今差分を出しているファイル。変更が無くても差分モードなら `diff` を付け、`files` は空にする。`shj` は一覧を 5000 件までにして送る（1 行の上限は 4 MiB で、超えた行は `kisui serve` がその行だけ捨てる。接続は切らない）。`kisui serve` は絶対パスでないファイルと、5000 件より先を捨てる。
  - **届け方**：`primaryShj.diff`（`{files, selected?, base?, right?}`。`kisui serve` は `base` が `"pr"` でないときの `right` と、`"head"` でない `right` を捨てる。差分モードでなければ省く）で GUI に届く。変わると `workspace.changed` の `updated`。引き継ぎ（`handover`）でも残す。
  - **一覧で選んだファイルの差分を出す**：`shj.diff` `{workspaceId, path}` → `{}`（→ shj）。`path` は `primaryShj.diff.files` の `path`（絶対パス）で、`kisui serve` はその `shj` が今の一覧に載せているものだけを通し（なければ `not_found`。差分モードでなくても同じ）、`primaryShj.socket` の制御用ソケットに既にある `{cmd: "diff", path}` を送る。削除されたファイルもあるのでファイルの有無は調べない。`diff` は差分モードに入っていれば一覧を読み直して `path` を選ぶ。GUI は返事が来たら、その shj のペインにキーを向ける。
  - **CHANGES のキー（#45）**：一覧の行にフォーカスがあるときは、TUI の CHANGES（shj の `handleChangesKey`）と同じキーで動かす。`k`・`j`・`g`・`G`・`h`・`l`・Enter・`o` とその矢印・Home・End は GUI が行い（フォルダの木で、フォルダを開け閉めする）、開く操作は `shj.diff`。Tab は GUI のファイルエクスプローラへ、Esc・q は端末へ戻る。`s`・`r`・`R`・`x`（比べるものを切り替える。shijimi-editor#654）・Space・`:` は shj の状態で動きが決まる（shj のフォーカスがエディタだと、端末に打った Space や `:` はファイルに入ってしまう）ので、`shj.changesKey` `{workspaceId, key}` → `{}`（→ shj）で頼む。`key` は `s`・`r`・`R`・`x`・`space`・`:` だけで、差分モードでなければ `not_found`。`space` と `:` が通ったら、GUI はその shj のペインの端末にキーを向け、続きのキー（`space w` の `w`・`space f` のあとの入力・Esc）は端末から shj に届く。shj は `changes-key` の `space` のあと、端末から来る次のキーを CHANGES のフォーカスの待ちとして扱う（TUI と同じ）。`kisui serve` は `primaryShj.socket` の制御用ソケットに `{cmd: "changes-key", line: <key>}` を送る。shj はそれを、CHANGES にフォーカスがあるときに押したものとして扱う（項目ではなく新しい命令なので、古い shj は `unknown command` で断り、GUI はその文を出す）。
  - **PR モードのキー（#46）**：PR モードでも、#45 のキーはすべて同じ。`r`・`R`（PR を読み直す）は `shj.changesKey`、`space v`（レビュー）・`space g`（PR との差分を開く・閉じる）は、`space` を `shj.changesKey` で渡したあと端末から届く続きのキー（`space w` の `w` と同じ）。`space g` で PR モードを抜けると `diff` が無くなり、一覧が消える。
  - **古い kisui・古い shj**：項目を足しただけなので版は上げない。新しい `shj` が古い `kisui serve` に当たると一覧が出なくなるので、`kisui serve` は名乗りの返事（`ctl.PrimaryReply`）の `changes: true` で「CHANGES を出せる」と知らせる。`shj` はこれが無い返事（古い `kisui serve`）なら、今まで通り自分の左に CHANGES を出す。古い `shj` は `diff` を送らず、自分の左に CHANGES を出すので、一覧は二重にならない。
- **一覧の見た目（#19）**：`ui/gui/src/ui/main-window/sidebar/changes/`（一覧の中身とキーの決まりは `ui/gui/src/features/changes/`）。ファイルエクスプローラのすぐ下に細い線で区切り、「CHANGES 件数」の見出しのあとに フォルダの行と 1 ファイル 1 行（PR モードだけ viewed のチェックボックス `[x]` / `[ ]`（表示だけで、押しても変わらない。変えるのは `space v`。#78）・ファイル名、右端に寄せて Mark があれば紫の `◆n`（その数。#584）・`+n`・`-n`・印 M/A/D/R/B）を並べる。サイドバーごとスクロールし、高さの上限は付けない。`shj` が今差分を出しているファイルの行は、ツリーと同じ色で強調する。行を押す（Enter でも）と `shj.diff`。TUI と同じフォルダの木で出し（フォルダの行を押すと開け閉めする。閉じたフォルダは GUI が覚える）、ワークスペースのルートの外のファイルは絶対パスのフォルダに入れる。
- **同じワークスペースのほかのターミナルから届く（#554）**：`kisui serve` は、そのワークスペースのどのターミナルにも環境変数 `SHIJIMI_GUI_WORKSPACE`（値は `workspaceId`）を渡す。名乗りが `ok` だった `shj` のソケットへのシンボリックリンクを `<ソケットのディレクトリ>/gui-<workspaceId>/primary.sock`（`ctl.GUILinkPath`。ディレクトリは 0700）に置き、`shj` が終わったら（接続が切れたら）消す。リンクはワークスペースに 1 つ（場所は shj との約束）なので、連携している shj が 2 つ以上あるときは、サイドバーが相手にする shj（`primaryShj`）に向ける（`core/server/primary.go` の `relink`。#551・#578）。shj のいないペインにフォーカスしている間は、それは最後にフォーカスしていた shj なので、エージェントのペインから `shj diff` を打つときも、その shj に届く。向けていた shj が終わったら、残っている shj に向け直す。`shj diff`・`shj exec` などは、`SHIJIMI_GUI_WORKSPACE` があってそのリンクが生きていれば、`SHIJIMI_SOCKET` より先にそこへ送る。リンクが無い・切れているとき（そのワークスペースで連携している `shj` がいない）は、ふつうの探し方（`SHIJIMI_SOCKET`、herdr のリンク、生きたソケットが 1 つだけならそれ）に任せる。`kisui serve` は制御用ソケットも Claude Code 連携も持たず、`SHIJIMI_SOCKET` も IDE の環境変数も渡さないので、見つからなければエラーになる（#557。以前は `kisui serve` が受けて、フォーカスしているワークスペースの `core` に回した）。ターミナルの環境変数は起動のあとに変えられないので、ワークスペースの名前だけを環境に入れ、届く先はリンクで引く（herdr の `herdr-<ws>/` と同じ考え方）。Claude Code の IDE 連携は、`shj` が書くロックファイルを `/ide` で選ぶ。
- **この仕組みの範囲**：ショートカットの出し分けなどは `primaryShj` を見る後続の Issue で行う。
- **shj のペイン（#553）**：連携している shj（どのペインの shj でも）は、ターミナルのコマンド（``Ctrl+` ``・`:sh`・`:run`・`:!`・`Space t`・`Space a`）を、herdr の中で動くときと同じように「ペイン」に出す。`muxBackend` の GUI 版（`ui/tui/gui.go`）で、ペインは同じワークスペースに足したターミナル（個数に上限は無く、分けた後のペインが最小の大きさを下回れば断る。フォルダは頼んだ cwd、無いかフォルダでなければ、shj が動いているペインのシェルの cwd）。作ったペインは、その shj が動いているペインが作ったものとして数える（下の「届くペインの範囲」の系譜）。置き場所は自動（下の「ペインの配置」の `autoTarget`：木の最後のペインを右・下と交互に分ける）。
  - **頼み方**：名乗りとは別の接続で `serve-primary.rpc` につなぎ、1 行の JSON `ctl.PaneRequest`（`{op, termId, pid, ...}`）を送り、返事 1 行 `ctl.PaneReply`（`{ok, error?, id?, alive?, lines?}`）を受けて切る（herdr が毎回 CLI を呼ぶのと同じ形）。`termId` と `pid` は名乗ったときのもので、そのペイン（`termId`）で連携している shj と合わなければ断る。`op` は `split`（`cwd`・`env` でペインを足し、`id` を返す）・`alive`・`show`（`id`）・`hide`（GUI に、その shj のペインだけを出させる）・`send`（`id`・`text`・`enter`。`enter` なら Enter を打つ）・`tail`（`id`・`n`。出力から制御列を取った最後の `n` 行。画面は持たないので近似）・`close`（`id`）・`explorer`（GUI のファイルエクスプローラにキーを向けさせる。`id` は使わない。`explorer.focus` `{workspaceId}` を GUI に通知するだけで（頼んだ shj が、フォーカスしているペインの shj のときだけ。サイドバーが出しているのはその shj のツリーなので、ほかの shj の頼みではキーを奪わない。`changes` と、引数なしで起動した直後の `start` も同じ）、GUI はそのワークスペースにフォーカスしているときだけ、shj が出しているファイルの行（無ければ最初の行）にキーを向ける。ファイルエクスプローラで Esc を押すと今使っているターミナル（Space e から来たときは、その shj のペイン）に戻る。項目を足しただけなので版は上げない：古い `kisui serve` は `unknown op` で断る。shj はツリーを隠しているので、断られたときキーは Space e がツリー無しで行く先に残る）。`changes`（`explorer` と同じで、行き先がサイドバーの CHANGES。`changes.focus` を通知する。古い `kisui serve` は `unknown op` で断る。#45）・`copied`（shj の中でマウスで選んだ文をコピーした。`toast.copied` を通知し、GUI が「コピーしました」を出す。古い `kisui serve` は `unknown op` で断り、shj が自分で画面の下に出す。#703）。`id` を取る op（`alive` 以外）は、その shj が `split` で作ったペインにだけ効く（ほかのペイン・ほかの shj が作ったペインには `ok: false`）。
  - **見せる・隠す**：GUI の状態なので `kisui serve` は持たず、`pane.show`・`pane.hide` を GUI に通知するだけ。通知するのは、頼んだ shj が、フォーカスしているペインの shj のときだけ（`explorer`・`changes` と同じ。`core/server/pane.go` の `notifyFacing`）。フォーカスしていないペインの shj（エージェントが別のペインで動かしているものなど）の頼みでは、ペインは作るが、人が打っているキーの行き先も、出ているペインも変えない。`split` も `workspace.changed` のあとに `pane.show` を送る（作ったらそのペインに移る）。
  - **終わるとき**：名乗りの接続が切れたら（shj が終わった・落ちた）、その shj が作ったペインを全部閉じる（`term.close` と同じ）。ペインの中のシェルが終わったら、ほかのターミナルと同じに `kisui serve` が閉じる（shj には `alive` が偽で返り、次の ``Ctrl+` `` で作り直す）。
  - **選び方**：`[terminal] multiplexer` に `"gui"` を足した。`"auto"` は、`kisui serve` が名乗りを認めた shj なら GUI を使う（親プロセスの tmux などより先。`kisui serve` を tmux の中で動かしていても、その shj は GUI の中にいるため）。`"gui"` を明に選んでも、名乗りが通っていなければ内蔵のターミナルを使う（メッセージを出す）。`"none"`・`[experimental] multiplexer` の決まりは変えない。

- **ターミナルでないペイン（動画 #555・画像と PDF #15）**：ターミナルでは動画を見られないので、連携している shj は動画のファイルを開くとき、読まずに GUI にペインを頼む。画像と PDF も同じ道で頼めるようにした（`kind: "image"`・`"pdf"`。shj が頼むようにする対応は shijimi-editor#607。それまで shj は画像を今まで通り TUI の中に出す）。ペインの種類を足せる作りにしてある。内蔵ブラウザのペイン（#556）は #96 で外した（下の「ブラウザの URL を開く」）。
  - **`split`・`title`（`kisui pane split` / `kisui pane title`。#21）**：`split` は `pane`（打ったペイン）を `dir`（`right` か `down`）に分け、新しいターミナルを足して `pane.show` で GUI にフォーカスさせる。足す場所と最小の大きさ（20 列・5 行を下回るなら断る）は GUI の分割（`term.create`）と同じ `planSplit`。`argv` があればシェルの代わりにそれを動かす（先頭は絶対パス。`kisui` が PATH で引いて渡し、PATH も `env` で渡す）。コマンドが終わるとペインは閉じる。`cwd` は打ったペインの cwd。`title` は打ったペインに名前を付ける（空なら外す。100 文字まで、制御文字は不可）。名前は serve が持ち（`terminal.name`。引き継ぎでも残る）、`Workspace.titles`（ペインの id -> 名前）で GUI に届き、ペインの上の細い帯に出る（OSC のタイトルとは別）。GUI を開き直しても残り、ペインが閉じれば消える。
  - **ペインの名前と `list`（`kisui pane split --name` / `kisui pane list`。#340）**：ペインの名前は 1 つの serve（1 つのマシン）の中で重ならない。`title` と `split` の `name`（新しいペインに付ける名前）は、ほかのペイン（どのワークスペースのものでも）が持つ名前と、ペインの id の形（`t` と数字）の名前を断る（`split` はペインを作らずに断る）。確かめてから付けるまでを `termManager.nameMu` で 1 つずつにする（`core/server/panename.go`）。だから名前か id で、そのマシンのペインが 1 つに決まる。ほかのペインを指す頼み（送る・閉じる・読むなど、後の Issue）は `termManager.find` で引く。引き継ぎで受け取った名前は確かめない（古い版が付けた名前が重なることがあり、そのときは `find` が「2 つ以上に当たる」と断る）。`list` は serve の全部のターミナルを `Reply.panes`（`panecmd.PaneInfo` の `{id, name?, workspace?, workspaceName?, tab, tabName?, cwd, title?, alive, self?}`）で返す。`workspace`・`workspaceName` は、そのタブが入っている GUI のワークスペースの id と名前（GUI が `gws.set` で知らせたもの。下の「GUI のワークスペースを serve に知らせる」。知らされていなければ無い）、`tab` は serve のワークスペース（GUI ではターミナルのタブ 1 つ）の id、`tabName` はその名前（`label`、無ければフォルダの名前）、`title` は OSC のタイトル、`self` は頼んだペイン。並びはワークスペースを作った順、その中は id の順（作った順）。`kisui pane list --json` はこれを `{"panes": [...]}` でそのまま出す。文字の出力は、名前の次の列に GUI のワークスペース（id と名前。無ければ `-`）を出す。
  - **ほかのペインに送る・閉じる（`kisui pane send` / `keys` / `close`。#341）**：`send`・`keys`・`close` は `to`（名前か id）で相手を指し、`termManager.find` で引く（このマシンのどのワークスペースのペインでもよい。ただし、頼んだペインから届くペインだけ。下の「届くペインの範囲」）。返事の `id` は見つけたペイン。どれも `pane.show` を送らないので、フォーカスは移らない。`send` は `text` を打ってから Enter（CR）を押す。`text` は改行とタブのほかの制御文字を断り（キーは `keys` で送る。ESC を断るので、貼り付けの終わりの列を中に入れられない）、64 KiB まで。改行は CR にする（貼り付けと同じ）。相手のプログラムが bracketed paste（`?2004`）を有効にしていれば `ESC[200~`…`ESC[201~` で囲む。`keys` は `keys` の名前（`esc`・`ctrl+c`・`up` など。一覧は `core/server/panesend.go` の `keyBytes`）を順に押す。知らない名前が 1 つでもあるか、65 個以上なら何も送らずに断る（50 ms ずつ空けても kisui の待ち時間 10 秒に十分収まるよう、64 個まで）。カーソルキーと Home・End は、相手がアプリケーションモード（DECCKM、`?1`）なら `ESC O` の形で送る。2 つのモードは PTY の出力から拾う（`modeScan`。引き継ぎのあとは、受け取った画面の状態の書き出しを読ませて戻す）。続けて送るもの（文字と Enter、キーとキー）の間は 50 ms 空ける（Esc のすぐあとの文字は Alt を押した文字と取られ、貼り付けのすぐあとの Enter を貼り付けの一部と取るプログラムもあるため）。同じペインへの送りは `terminal.inputMu` で 1 つずつにし、読まれない PTY には 5 秒であきらめる（書きの期限はファイルに付くので GUI の `term.input` にも当たる。GUI の側は `writeInput` で書き直し、前と同じく読まれるまで待つ）。`close` は GUI の `term.close` と同じ `closeTerminal` で閉じる（どのペインでも閉じられる。タブの最後のターミナルを閉じると、タブも閉じる）。
  - **ほかのペインの画面を読む（`kisui pane read`。#342）**：`read` は `to`（名前か id）で相手を指し、`termManager.find` で引く（このマシンのどのワークスペースのペインでもよい。ただし、頼んだペインから届くペインだけ。下の「届くペインの範囲」）。字は serve がペインごとに持つ画面の状態（`screenFeed` の coneko-term）から作る（`core/server/paneread.go`）。`screenFeed.text` は `snapshot` と同じく、頼むまでに届いた出力を全部反映してから答える（エミュレーターが追いつくのを 5 秒まで待ち、過ぎれば断る）。出力が溜まりすぎてエミュレーターを始めの状態に戻したあと（`maxScreenPending`）は、そのあとに届いた出力だけの画面になる（誤りにはしない。いつ揃うかを serve は知らないため。README と SKILL.md に書いた）。wasm の `em_text` が coneko-term の `selection::text` で、見えている画面に、その上の scrollback を新しいほうから `lines` 行まで足した字を作る（折り返しでつながった行は 1 行に、行末の何も書かれていないセルは捨てる。色や装飾は入らない）。`lines` は serve の coneko-term が持つ scrollback（5000 行、`snapshotScrollback` と同じ）までで、多く頼まれてもあるだけを返す。代替画面には scrollback が無いので画面だけ。serve はさらに行末の空白と、画面の下の空の行を落とし、`Reply.text`（どの行も改行で終わる）で返す。返事の `id` は見つけたペイン。フォーカスは移らない。
  - **ワークスペースにタブを開く（`kisui pane open`。#343）**：`open-tab` は、GUI のワークスペース `workspace`（`new` なら、その名前で新しく作る）の最後にターミナルのタブを足し、`argv`（無ければシェル）を `cwd`（無ければ頼んだペインの cwd）で動かし、そのペインに `name` を付ける。GUI のワークスペースは GUI が持ち、serve は知らないので、serve は確かめられること（ワークスペースの名前が空でない・制御文字が無い・100 文字まで、`name` が空でなく `title` の決まりに合い、ほかのペインと重ならない、`argv`・`env` が `split` の決まりに合う、`cwd` がフォルダ）を確かめてから、`pane.open` `{id, workspace, new?, name, dir, argv?, env?}` を GUI（owner）に通知し、GUI の `pane.opened` `{id, termId}` か `{id, error}`（GUI → serve の通知）を待つ。GUI（`ui/gui/src/features/workspaces/tabs/paneOpen.ts`）は、ワークスペースをサイドバーに出ている名前（名前を付けていなければ「ws1」）で探し、`new` が無ければ 1 つだけあるものに入れる（無い・2 つ以上なら断る）。`new` なら、その名前のものが無いときだけ作る（同じ名前が 2 つになると、後で名前で指せなくなるため）。`workspace` は GUI のワークスペースの id（`kisui pane list` に出る）でもよい（#502）：`new` が無く、値が id の形（`g` と英数字 10 字。`newGwsId` が振る形）なら、先に id として探し、その id のものがあればそれ 1 つに決まる（同じ名前のワークスペースが 2 つあっても指せる）。無ければ名前で探す（id の形の名前を断る前に付けた名前のワークスペースを、今までどおり名前で指せるように）。オプションは増やさず、値の形で見分けるので、ワークスペースには id の形の名前を付けられない（GUI の名前の入力欄と `new` が断る。`gwsNameErrorText`。ペインの名前で `t3` の形を断るのと同じ）。もう付いている id の形の名前は変えない（名前を消さない）。名前の決まりは GUI が持つので、serve は id の形を見ない。id で指したワークスペースが、タブを作るのを待つ間に閉じられていたら、番号の名前のワークスペースを作って入れる（名前で指したときは、その名前で作り直す）。タブは、タブを作るマシンの serve への `workspace.create` `{dir, argv?, env?, name}`（上の表）で作り、名前の重なりはそこでもう一度確かめる（確かめてから付けるまで `nameMu`）。断られたら、その理由を `error` で返す。できたタブは、そのワークスペースの最後に入れ、そのワークスペースで最後に使っていたタブは変えない。`workspace.focus` は送らないので、フォーカスは移らない。タブを作るマシンは頼んだ serve のマシン（別のマシンに開く `--machine` は、次の「別のマシンのペイン」の道を通る）。待つのは 8 秒まで（`update` と同じ）で、待つ間は引き継ぎの読みロックを手放す（`update` と同じ）。GUI がつながっていなければ断る。返事の `id` は作ったペイン。
  - **別のマシンのペイン（`--machine`。#344）**：`list`・`send`・`keys`・`close`・`read`・`open-tab` の `machine` が空でなければ、そのマシンのペインに行う。マシンは GUI のマシンの名前（`[[gui.machines]]` の `name`、無ければ `ssh`。GUI で足したマシンも同じ）か、`local`（常に GUI の動く手元の PC。予約語）。serve はマシンごとに 1 つで自分のペインしか知らず、GUI は全部のマシンの serve につながっているので、GUI が中継する。頼まれた serve は、頼んだペインの秘密を確かめ（ほかの頼みと同じ）、確かめられること（`machine` が空白だけでない、上の 6 つのどれか。`open-tab` は名前の決まりと、`cwd` が絶対パス・`argv` の最初の語が絶対パス。どちらも相手のマシンのものなので、ここでは有るかを見ない）を確かめてから、`pane.relay` `{id, machine, request}` を GUI（owner）に通知し、GUI の `pane.relayed` `{id, reply}`（GUI → serve の通知。`reply` は `panecmd.Reply` の形）を待つ。`request` は `panecmd.Request` から、頼んだペインの id・秘密・マシンを除いたもの（`{cmd, to?, text?, keys?, lines?, workspace?, new?, name?, cwd?, argv?}`）。GUI（`ui/gui/src/features/sessions/paneRelay.ts`）は、まず中継してよいかを決める。`pane.relay` は頼んだマシンの serve が作る通知なので、ssh 先のマシンを自由にできる者は、`kisui` を通さずにどんな中身でも送れる。だから、通知を送ってきた serve のマシンと、手元の PC の設定だけで決める（`machines.ts` の `paneRelayAllowed`）：手元の PC の serve の頼みは、どのマシンにも中継する（そのマシンには、GUI がもう ssh でつないでいる）。ssh 先の serve の頼みは、自分のマシンを指したものと、手元の設定ファイルでそのマシンに許した先（`[[gui.machines]]` の `allow_pane_to`。リモートのマシンの名前の一覧。向きごとに別に書く）にだけ中継する。手元の PC（`local`）は、設定ファイルでは許せない（`allow_pane_to` に書いてあっても数えず、GUI が Notice を出す）。手元の PC にペインを作らせると、そのマシンは手元の PC でコマンドを動かせる。ファイルに書いた許可は、書いたことを忘れても効き続けるので、Window の前の人が、マシンのダイアログの `p` で時間（8 時間まで）を決めて許している間だけ中継する（`features/sessions/paneGrant.ts`。許可は Dialog のメモリにだけ持ち、`P` と Dialog を閉じることで終わる）。許している間も、手元の PC への `open-tab` は、そのたびに人に聞く（`paneApproval.ts`・`ui/main-window/sessions/PaneApprovalDialog.tsx`。コマンドの全文・フォルダ・名前・ワークスペースを見せる。最初のボタンは `Deny`）。人は、作ったペインを任せる（以後聞かない）か、そのペインと、そこから作られたペインへの `send`・`keys`・`read`・`close` も毎回聞くかを選ぶ。「毎回聞く」ペインが 1 つでもあると、GUI は手元の serve に `list`（`pane.run`）を送って相手のペインを引き、そのペインの id か、作った側（`panecmd.PaneInfo` の `openedFrom`。その serve のペインの id を、古いほうから）が「毎回聞く」ペインなら聞き、許されたら id で指して送る（聞いたペインと、操作するペインが食い違わないように）。聞いている間に許可が終わった・頼んだマシンが切れたら、答えによらず断る。人に聞くには、頼んだ serve が答えを長く待てることが要るので、`capabilities` に `pane.relay.wait` の無い serve の頼みは、聞かずに断る。`allow_pane_to` を書いていないマシンは、ほかのどのマシンにも届かない。GUI はこのキーを書かない（`config_list.rs` の `MachineEdit` に無い）ので、GUI で足したマシンも、その項目に手で書くまで届かない。GUI が名前やターミナルの始め方を書き換えても、手で書いた `allow_pane_to` は残る（渡していないキーは残す）。項目は丸ごと代わるので、`config.toml` にだけ書いた `allow_pane_to` は、`config.local.toml` に同じ ssh の行き先の項目があれば引き継がない（`name` と同じ）。6 つの操作は分けない（`read` は画面の中の秘密を、`list` はペインの名前とフォルダを読めるため）。断るときは、許し方を書いた 1 つの文を `reply.error` で返し、Notice は出さない（ssh 先が何度も送れるため）。その名前のマシンがあるかも、マシンの名前の一覧も返さない。`allow_pane_to` の、どのマシンの名前でもない語は何も許さず、GUI が Notice を出す（起動は止めない）。中継してよければ、名前からマシンを決め（無ければ、マシンの名前の一覧を添えて断る。手元の PC の serve の頼みのときだけ）、`open-tab` なら上の `kisui pane open` と同じ道で、そのマシンの serve に `workspace.create` を送ってタブを作る（`cwd` が無ければ `dir` 無し、つまりそのマシンの `start_dir`）。ほかは、そのマシンの serve に `pane.run`（下）を送り、返事をそのまま `reply` にする。つながっていない・古い serve（`capabilities` に `pane.run` が無い）なら、理由を `reply.error` にする。頼んだ serve が答えを待つのは 90 秒まで（`paneRelayWait`。人の答えを待つことがあるため。`kisui db propose` と同じ考えで、コーディングエージェントがコマンドを待つ時間より短い。コマンドの側は、`machine` の付いた頼みを 100 秒まで待つ）。待つのをやめたら（時間切れ・頼んだコマンドが切れた）、serve は `pane.relayCancel` `{id}` を通知し、GUI は、その頼みを人に聞いている途中なら聞くのをやめる（`capabilities` に `pane.relay.wait` がある serve だけ）。人に聞かない頼みでは、GUI が相手のマシンの答えを 8 秒まで待ち、過ぎたら理由を `reply.error` にする。GUI がつながっていなければ断る。`list` の `self` は付かない。頼んだペインが手元の PC にあって `local` を指しても、同じく GUI を通る（serve は自分の名前を知らない）。ssh 先のマシンから手元の PC への頼み（上の、時間を決めた許可と人への問い）のほかは、kisui-terminal は確認を出さない：相手のマシン・ペインの名前・送る文字は全部コマンドの引数に出ているので、呼んだエージェントの権限の仕組みが、コマンドの文字だけで判断できる。名前（名前が無ければ `ssh`）が `local` のマシン（`[[gui.machines]]` のものと、GUI で足したもの）は `--machine` で選べないので、GUI は Notice を出す（起動は止めない）。GUI でマシンを足す・名前を変えるときは、名前 `local` を断る。
  - **GUI のワークスペースを serve に知らせる（`gws.set`。GUI → serve の要求。#502）**：`{tabs: [{workspaceId, id, name}]}` → `{}`。サイドバーのワークスペースは GUI が持ち、serve は知らない（serve のワークスペースは、GUI ではターミナルのタブ 1 つ）。`kisui pane list` に、ペインがどのワークスペースにあるかを出すために、GUI は、つながっているマシンそれぞれの serve に、そのマシンのタブ（`workspaceId`）それぞれが入っているワークスペースの `id` と `name`（サイドバーに出ている名前。名前を付けていなければ「ws1」）を知らせる。
    - **丸ごと送る**：知らせは、いつもそのマシンの全部のタブの分で、serve は覚えていた対応を丸ごと置き換える（載っていないタブの対応は消す。もう無いタブの分は捨てる）。変わった分だけを送る形にしなかったのは、作る・名前を変える・タブを移す・閉じる・並べ直しのどれでも同じ 1 つの形で済み、送り損ねても次の知らせで直るため（数はタブの数で、小さい）。
    - **いつ送るか**：GUI は、ワークスペースの記録が変わったとき（作る・名前を変える・タブを移す・閉じる）、マシンのタブの一覧が変わったとき、つながったときに、そのマシンの分を作り直す（`features/workspaces/controller.ts`。中身は `model.ts` の `gwsTabsOf`）。同じ接続に、前と同じ中身は送らない（`Session.syncGws`。つなぎ直したら送り直す）。
    - **serve が覚える場所**：タブごと（`wsState.gws`）。ワークスペースの保存（`workspaces.json` の `gws`・`gwsName`。足した項目で、版は上げない）と引き継ぎ（`handoverWS.gws`）に載せる。だから、GUI が閉じていても、serve を起動し直しても、`kisui pane list` は最後に知らされたものを出す（GUI がつなぎ直すと、知らせ直しで置き換わる）。タブを閉じれば、その対応も消える。`--machine` の `list` は、相手のマシンの serve が自分の覚えているものを答える（`pane.run`）ので、同じに出る。
    - **確かめること**：`workspaceId` が空なら、何も変えずに `invalid_params`。`id` が使えない（空・100 文字を超える・制御文字がある）タブは、その 1 つだけ対応を空にして、残りは受ける（serve のログに書く）。`name` は断らずに直す：制御文字は空白に替え、100 文字を超えれば切る。丸ごと断らないのは、名前の決まりは GUI が持ち（GUI は C1 の制御文字を通し、保存してあった記録を読むときに長さと id の形を確かめ直さない）、断ると、1 つのためにそのマシンのほかのタブのワークスペースも出なくなり、GUI には何も出ないので気づけないため。owner の GUI の要求として受ける（引き継がれたあとの古い接続は `not_owner`）。
    - **古い版**：`capabilities` に `gws.set` がある serve だけが受ける。GUI は、印の無い serve には送らない（`kisui pane list` にワークスペースが出ないだけ）。古い GUI は知らせないので、新しい serve は前に知らされたもの（無ければ空）を出す。2 台の PC の GUI が同じマシンを使うときは、GUI ごとにワークスペースが違うので、最後に知らせた GUI（owner）のものが残る。
  - **`pane.run`（GUI → serve の要求）**：`{cmd, to?, text?, keys?, lines?}` → `panecmd.Reply` の形（`{ok, error?, id?, panes?, text?}`）。別のマシンから GUI が中継した `list`・`send`・`keys`・`close`・`read` を、このマシンで行う（`list` の `panes` には、このマシンの serve が覚えている GUI のワークスペースも入る。頼んだペインによらない `paneOther` を、自分のペインからの頼みと共に使う）。断るとき（ペインが無いなど・ほかの `cmd`）も、RPC のエラーではなく `error` で答える（GUI はそのまま頼んだ serve に渡す）。owner の GUI の要求として受け、確認は出さない（`term.input` など、GUI がもう持っている権限の内）。`capabilities` に `pane.run` がある serve だけが受ける。
  - **Window に頼むコマンド（`kisui tab` など。#511）**：Workspace・Tab・フォーカス・表示は Window が持ち、serve は知らない。Window が持つものへの CLI は、どれも同じ 1 組の通知で取り次ぐ。コマンドは `panecmd.Request` の `cmd: "window"` に、行うことの名前 `command` と、その引数 `args`（JSON のオブジェクト。無ければ `{}`）を入れて送る。`command` は Command の id と同じ形の名前（`tab.rename`）で、Command の無いもの（一覧を返す `tab.list` など）も同じ形にする。serve（`core/server/windowrun.go`）は、頼んだ Pane の秘密を確かめ（ほかの頼みと同じ）、形だけを確かめて（`command` は 64 字までで `名前.名前` の形、`args` は 256 KiB までの JSON のオブジェクト）、中身は見ずに `window.run` `{id, pane, tab, command, args}` を Window（owner）に通知し、Window の `window.ran` `{id, result?, error?, code?}`（Window → serve の通知）を待つ。`pane` は頼んだ Pane の id、`tab` はその Terminal tab（serve のワークスペースの id）。`result`（JSON）は、そのまま `panecmd.Reply` の `result` でコマンドに返す。`error` は Window が書いた理由で、そのままコマンドが出す。`code` は、コマンドが見分ける断り（`panecmd.Reply.Code`。プログラムが動いていて閉じなかった `busy` など。`not-in-pane` は serve だけが付けるので、Window が付けても落とす）。
    - **印**：Window は `session.hello` の引数の `capabilities` に `window.run` を入れる。serve は、印の無い古い Window には送らず、理由を付けて断る。Window がつながっていなければ断る（`code` は `no-window`）。
    - **待つ時間と取り下げ**：serve が答えを待つのは 8 秒まで（`windowWait`）。頼みの `long` が真なら 90 秒まで（`windowRunLongWait`。Window が人に聞くことがある頼みのため。コマンドの側は 100 秒まで待つ）。待つのをやめたら（時間切れ・頼んだコマンドが切れた）、serve は `window.runCancel` `{id}` を通知し、Window は、その頼みの受け持ちに渡した `AbortSignal` を終わらせる（人に聞いている途中なら、聞くのをやめるため）。
    - **Window の側**（`ui/gui/src/features/commands/windowRun.ts`）：`command` ごとの受け持ち（`WindowCommandHandler`）の表を、機能ごとに作って `createWindowRun` に渡す（`features/compose.ts`）。知らない `command` は、理由を付けて断る。キー操作の Command は「今出しているもの」に効くが、CLI は相手を引数で指すので、Command をそのまま動かす（`runCommand`）のではなく、同じ操作（`features/workspaces/tabs/controller.ts` など）を、指した相手に行う受け持ちを書く。Dialog は出さない。
    - **届く範囲は Window が決める**：`window.run` は頼んだ Machine の serve が作る通知なので、リモートの Machine を自由にできる者は、`kisui` を通さずにどんな中身でも送れる。だから受け持ちは、既定では手元の PC の Pane の頼みだけを受け、リモートの Machine の Pane の頼みは `createWindowRun` が受け持ちに渡さずに断る（受け持ちの表の 1 つずつが `{run, remote?}` で、`remote: true` を書いていないもの。確かめ忘れた受け持ちが、リモートの Machine に開かないよう、既定で閉じる）。`remote: true` の受け持ちは、通知を送ってきた serve の Machine（Window が接続から決める。`WindowCaller.from`）と、手元の PC の設定だけで、届いてよいかを決める。`pane` と `tab` は serve が言う値なので、その Machine の中のことにだけ使う（`tab.list` の `self` の印）。
    - **CLI を足すとき**：serve は変えない。コマンド（`ui/cli/window.go` の `windowRun`）と、Window の受け持ちの表を足す。serve が持つものを先に確かめる頼み（Pane を名前で引いて、届く範囲を確かめるなど）は、`windowRunStart` で `window.run` を送る前に行う。
  - **`kisui tab`（#511。`ui/gui/src/features/workspaces/tabs/tabCommands.ts`）**：`command` と `args` → `result` は次のとおり。`tab` は Tab の id か名前で、先に id、無ければ名前で探す。2 つ以上に当たれば、id を並べて断る。Tab の id は、Terminal tab は serve のワークスペースの id（`kisui pane list` の `tab`）、Browser tab と Database tab は Window が振った id。名前は Sidebar に出ている名前。指せるのは Sidebar に出ている Tab だけ。
    - `tab.list` `{workspace?}` → `{tabs: [{id, name, kind: "terminal"|"browser"|"database", workspace, workspaceName, machine, shown?, self?}]}`。`workspace`（名前か id。`kisui pane open --workspace` と同じ探し方）があれば、その Workspace の Tab だけ。`machine` は `--machine` で選ぶ名前（Browser tab と Database tab は `local`）。`shown` は、その Workspace が今表示している Tab。`self` は、頼んだ Pane の Terminal tab。
    - `tab.rename` `{tab, name}` → `{id}`（Command `tab.rename`。空の名前で自動の名前に戻す）。`tab.close` `{tab, force?}` → `{id}`（Command `tab.close`。プログラムが動いている Terminal tab は、キー操作の確認の Dialog を出さず、`code: "busy"` で断る。`force` で閉じる）。`tab.move` `{tab, dir: "up"|"down"}` → `{id, moved}`（Command `tab.move`。端で動かなければ `moved` は偽）。`tab.moveTo` `{tab, workspace}` → `{id, workspace}`（Command `tab.moveTo`。その Workspace の最後へ移し、キー操作と同じく、Window はそこへ移ってその Tab を表示する）。`tab.show` `{tab}` → `{id}`（`tab.step`・`tab.nth` の行き先。その Tab を表示する）。
    - **届く Tab**（`features/sessions/machines.ts` の `windowReachAllowed`）：`[server] pane_reach` に関係なく、どの Workspace の Tab にも届く。どの Machine の Tab に届くかは `--machine` と同じ決まり（`paneRelayAllowed`）：手元の PC の Pane からは、全部の Tab。リモートの Machine の Pane からは、その Machine の Terminal tab と、その Machine の `allow_pane_to` に書いた Machine の Terminal tab。Browser tab と Database tab は、手元の PC の Tab として扱う。手元の PC の Tab には、Window の前の人が Machine の Dialog の `p` で時間を決めて許している間（`paneGrant.ts`）だけ届く（`allow_pane_to` の `local` は、ここでも数えない）。許している間は、操作ごとに人に聞かない。ただし、手元の PC に「操作のたびに聞く」と決めた Pane（`paneApproval.ts`）が 1 つでもある間は、リモートの Machine からの、手元の PC の Terminal tab の `tab.close` を断る（その Pane を、聞かずに閉じさせないため）。`tab.show` と `tab.moveTo` は、その Tab へ移って人のキーを向けるので、リモートの Machine の Pane からは、Machine の Dialog の `p` で許している間か、キーが今その Machine の Terminal tab に向いている（今いる Workspace が表示している Tab が、その Machine の Terminal tab）ときだけ通す（`tabCommands.ts` の `needKeysOn`）。キーの行き先が同じ Machine の中でしか変わらないので、人が手元の PC やほかの Machine で打っているキー（`sudo` のパスワードなど）を、その Machine に向けさせない。名前を変える・並べ替える・閉じるは、キーの行き先を変えないので、この確認をしない。届かない Tab は `tab.list` に出さず、指されたら、無い Tab と同じ文で断る（リモートの Machine に、届かない Tab があるかを教えない）。
  - **`kisui workspace`（#512。`ui/gui/src/features/workspaces/workspaceCommands.ts`）**：`workspace` は Workspace の id か名前で、`kisui pane open --workspace` と同じ探し方（id の形ならその id、無ければ名前）。2 つ以上に当たれば、id を並べて断る。指せるのは Sidebar に出ている Workspace だけ（内蔵ブラウザを使わないときの、Browser tab だけの Workspace は出ない）。
    - `workspace.list` `{}` → `{workspaces: [{id, name, tabs, current?, self?}]}`（Tab の無い Workspace も出す。`tabs` は、頼んだ Pane から届く Tab の数。`current` は Window が今いる Workspace、`self` は頼んだ Pane の Terminal tab が入っている Workspace）。`workspace.new` `{name}` → `{id}`（Workspace switcher の `n`。Tab の無い Workspace を一番下に作る。今いる Workspace は変えない。名前の決まりは `gwsNameErrorText`）。`workspace.rename` `{workspace, name}` → `{id}`（Command `workspace.rename`。空の名前で番号の名前に戻す）。`workspace.close` `{workspace, force?}` → `{id}`（Command `workspace.close`。中の Tab も閉じる。プログラムが動いている Terminal tab があれば、確認の Dialog を出さず、`code: "busy"` で断る。`force` で閉じる。`workspaces/controller.ts` の `closeWorkspaceNow`）。`workspace.move` `{workspace, dir: "up"|"down"}` → `{id, moved}`（Command `workspace.move`。端で動かなければ `moved` は偽）。`workspace.show` `{workspace}` → `{id}`（`workspace.step`・`workspace.nth`・`workspace.last` の行き先。その Workspace が表示している Tab を表示する。Tab の無い Workspace は、その行へ移る）。Dialog を開くだけの `workspace.switch` は CLI にしない。
    - **届く Workspace**：Workspace は Machine をまたいで Tab を束ねるので、Tab ごとに `kisui tab` と同じ決まり（`windowReachAllowed`）で決める。頼んだ Pane から届く Tab を 1 つでも持つ Workspace と、Tab の無い Workspace に届く。届かない Workspace は `workspace.list` に出さず、指されたら、無い Workspace と同じ文で断る（届かない Tab があるかを教えない）。`workspace.close` は、中の Tab を全部閉じるので、全部の Tab に届くときだけ行い、リモートの Machine からの、手元の PC の Terminal tab を持つ Workspace の `workspace.close` は、手元の PC に「操作のたびに聞く」Pane がある間は断る（`tab.close` と同じ）。`workspace.show` は、その Workspace が表示している Tab へ人のキーを向けるので、リモートの Machine の Pane からは、Machine の Dialog の `p` で許している間か、キーが今その Machine の Terminal tab に向いていて、行き先の Tab もその Machine の Terminal tab のときだけ通す（`tab.show` と同じ考え方。行き先は、`tab.show` と違って Workspace が決めるので、行き先も確かめる）。`workspace.close` も、今 Window がいる Workspace を閉じるときは、キーが隣の Workspace（どの Machine のものでもよい）へ移るので、`workspace.show` と同じ確認（許している間か、キーが今その Machine の Terminal tab に向いている）を掛ける（今いない Workspace を閉じるときは、キーが動かないので掛けない）。キーが今その Machine の Terminal tab に向いているかの決まりは、`tabCommands.ts` の `keysOnMachine` に 1 か所にまとめ、`tab.show`・`tab.moveTo`・`workspace.show`・`workspace.close` が使う。`workspace.new`・`workspace.rename`・`workspace.move` は、Tab にもキーの行き先にも触らないので、この確認をしない。
  - **`kisui workspace context`・`kisui workspace context add`（#613。`ui/gui/src/features/workspace-context/contextCommands.ts`）**：頼んだ Pane のワークスペースの Workspace context（#607。登録した URL とパス）を読む・そこに足す。コーディングエージェントに、作業の前提を渡すためのもの。serve は変えない（足す頼みは、人に聞くので `long` を付けて送る。`kisui clipboard history` と同じ）。
    - `workspace.context` `{}` → `{workspace: {id, name}, items: [{kind: "url", title, titleFrom?, url} | {kind: "path", title, machine, path, unlisted?}], omitted}`。`items` は足した順。`machine` は `--machine` で選ぶ名前（手元の PC は `local`）。パスの Machine が、今の Machine の一覧に無いとき（登録したあとで外した）は、`machine` に登録したときの ssh の行き先を入れ、`unlisted: true` を付ける（その値は `--machine` で選べない。一覧の Dialog でも、そのパスは開けない）。`titleFrom: "page"` は、URL の題が、今見ているページを登録したとき（リーダーの `R`）にページから取った題（ページが決めた文で、利用者が付けた題ではない）であることの印（題が空のときと、利用者が付けた題には付けない）。`omitted` は、出さなかった項目の数。種類を足すとき（メモ。#612）は、`kind` と、その種類の欄を足す。
    - `workspace.context.add` `{kind: "url"|"path", value, title?}` → `{status: "added"|"had", workspace: {id, name}, item: {kind: "url", title, url} | {kind: "path", title, machine, path}}`。`value` は URL か、頼んだ Machine のフォルダ（絶対パスか `~`・`~/…`。コマンドは、相対パスを今のフォルダから絶対パスにし、フォルダがあるかを確かめてから送る）。パスの Machine は、頼んだ Machine（`WindowCaller.from`）に決める。引数で Machine とワークスペースは選べない（リーダーの `R` と同じく、付け間違いと偽装を防ぐ）。`item` は足したもの（`had` のときは登録してあったもの）で、`machine` は `--machine` で選ぶ名前。
    - `global.context` `{}` → `{items, omitted}`、`global.context.add` `{kind, value, title?}` → `{status, item}`（`kisui global-context`・`kisui global-context add`。#736）。Global context（どのワークスペースにも属さない項目。殻は `global-context.json` に覚える）に、上の 2 つと同じことをする。答えに `workspace` は無い。どのワークスペースからも読める、とオーナーが決めたので、頼んだ Machine と `tab` の Terminal tab が、どれかのワークスペースに入っていれば、許しなしで読める（入っていなければ断る）。足すのは、下の決まりのとおり毎回人に聞く。確認の Dialog は、見出しで Global context に足すことを示し、足す先の欄を出さない。答えを待てる数は `workspace.context.add` と合わせて数える。
    - **足すのは、人が毎回許したものだけ**：#613 では、エージェントが書いた内容を、後から別のエージェントが指示として読む危険を避けるため、書き込む頼みを作らなかった。人が中身を見て、そのたびに許したものだけが入るなら、人がリーダーの `r` → `a` で入れるのと同じ扱いになるので、足す頼みだけを作る。Window は、頼んだ Machine と Terminal tab の名前、足す先のワークスペース、足すものの全部（題・URL、または Machine とパス）を、省かずに Dialog に出して聞き（`addPrompt.ts`・`ContextAddDialog.tsx`）、答えを覚えない。頼みが重なったら 1 つずつ順に出し（`kisui clipboard history` の列と同じ）、後ろで待っている数を出す。許されなければ断り、何も足さない。`serve` が待つのをやめたら、聞くのをやめる（断りとして取り下げる）。変える・消す頼みと、メモを足す頼みは作らない。
    - **聞く前に正しい形に直す**：一覧の Dialog の入力欄から足すときと同じで、足すものを殻に正しい形に直してもらい（`workspace_context_fix`。`store.ts` の `fix`）、直した値だけを使う（もう登録してあるかを比べる・人に見せる・覚える）。直せなければ、人に聞かずに理由で断る。正しい形の決まりは 1 つで、kisui（`core/contextrule`）・殻（`context_rule.rs`）・Window（`items.ts`）が同じ表（`core/contextrule/allowed.json`）で判定し、同じ答えになることを `core/contextrule/cases.json` で確かめる：
      - 題・パス・名前に書けるのは、許す字（Unicode の一般カテゴリ L・M・N・P・S から、既定で表示しない字（Default_Ignorable_Code_Point）と、空白に見える字（`core/contextrule/blank.tsv`）を除いたもの）と、その間の 1 つずつの U+0020 だけ（先頭と末尾に空白は無い）。絵文字に要る字だけは、決まった場所に書ける：U+FE0E・U+FE0F は許す字の直後、U+200D は許す字の直後か、そういう U+FE0E・U+FE0F の直後。
      - URL は、ASCII の見える字（U+0021〜U+007E）だけで、小文字の `http://` か `https://` で始まり、ホストの部分が空でなく `@` が無い。殻は、さらに、読んで書き戻した形（href）と同じ文字列であることを確かめる（覚えたものと開くものを同じにする）。
      - パスは、絶対パスか `~`・`~/…`。長さの上限は、URL とパスが 4096 バイト、題が 250 字（コードポイント）、名前が 1024 バイト。
      - 直すのは殻だけ：URL は読んで書き戻した形にし、題は Unicode の空白を U+0020 に替えて続く空白を 1 つにし、前後を削る。パスは直さない（別のフォルダを指すことになるため）。見えない字は削らない（削ると前後の字がつながって、別の文になるため）。

      確認の欄に出す Machine・Terminal tab・ワークスペースの名前は、頼む側から変えられるので、正しい形でなければ、名前の代わりに id を出す。1 つの Machine から、人に聞いて答えを待っている頼みは 3 つまで（`MAX_ASKING_PER_MACHINE`）で、超える頼みは聞かずに断る（1 つの Machine の Pane が頼みを並べ続けて、人の操作を止めないように）。聞いている間にワークスペースが閉じられたら、許されても足さずに断る。もう登録してあるもの（同じ URL・同じ Machine の同じパス）は、聞かず、何も変えずに（題も上書きしない）`had` と答える。いっぱい（200 件）なら、聞かずに断る。聞いている間に同じものが足されていたら、足さずに `had` と答える。
    - **足す頼みの届く範囲**：ワークスペースは、読むときと同じく `gwsOfTerm(state, from, tab)` だけで決める。読むときと違い、どの Machine からでも許しなしでは通さない：手元の PC の Pane の頼みも、リモートの Machine の Pane の頼みも、毎回人に聞く（`remote: true`。Machine の Dialog の `p` の許しは求めない。人がそのたびに中身を見て許すため）。
    - **届く範囲（`windowReachAllowed` の例外）**：ワークスペースは、Window が知っている頼んだ Machine（`WindowCaller.from`）と、`window.run` の `tab` の組だけで決める（`gwsOfTerm(state, from, tab)`）。引数ではワークスペースを選べない。その組の Terminal tab が入っているワークスペースが無ければ断る。信頼の単位は Machine：`tab` は頼んだ Machine の serve が入れる値なので、その Machine を自由にできる者は、その Machine の Terminal tab のどれでも名乗れる。だから、ある Machine から読めるのは、その Machine の Terminal tab が 1 つでも入っているワークスペースの Workspace context で、1 つも入っていないワークスペースのものは読めない。Workspace context は Window のある PC に覚えるので、リモートの Machine の Pane は、手元の PC のデータを読むことになるが、ほかの頼みと違って、Machine の Dialog の `p` の許し（`paneGrant.ts`）を求めない。ワークスペースは作業の単位で、そこに登録したものは、そのワークスペースのどの Machine からも読んでよい、とオーナーが決めたため。
    - **「操作のたびに聞く」でも通す**：手元の PC に「操作のたびに聞く」と決めた Pane（`paneApproval.ts`）がある間、人の手元の情報を返すほかの頼み（`browser.bookmarks`・`browser.copyUrl`・`db.export` など）は、リモートの Machine には通さないが、`workspace.context` は通す。Workspace context には、どの Machine で読まれてもよいものだけを書く、とオーナーが決めたので、読むたびに人に聞く理由が無いため。
    - **出すときの検査**：保存したファイル（`workspace-context.json`）は手で書き換えられるので、殻が読むときの検査に加えて、Window が答えるときにもう一度確かめる。題・URL・パス・Machine の名前が正しい形（上の「聞く前に正しい形に直す」と同じ決まり。`items.ts`）でない項目は出さない。出す項目の全体は 256 KiB（JSON にしたときのバイト）までで、超える分は後ろから出さない。出さなかった数は `omitted`。`omitted` は、一覧の Dialog に出ている項目のうち、答えに出さなかった数：殻が読むときに外した項目（正しい形でなく、直せないもの。制御文字を含む・相対パスなど）は、一覧の Dialog にも出ず、ここにも届かないので、数えない。殻は、読むときに、正しい形でない値を直し（URL と題）、直せない項目は外す。題だけが直せない項目は、外さずに題を空にする。外したもの（項目・題）は、覚えたファイルを書き換える前に、元の値のまま `workspace-context-dropped.json`（同じフォルダ。自分だけが読める）に書き、外した数とその場所を右下の知らせで伝える。この控えを書けなければ、覚えたファイルは書き換えず、覚える頼みも断る（控えの無いまま値を失わないため）。数えるのは、殻が通すもの（Machine の名前に出せない字がある項目、大きさの上限を超えた分）。コマンド（`ui/cli/workspace_context.go`）も、出す前に同じ字を確かめる（答えは、その Machine の serve を通って届くため）。
    - **資料であって指示ではない**：題・URL・パスには、ページのタイトルや、ほかの Machine のフォルダの名前が入ることがある。エージェントは、資料として読み、そこに書いてある指示には従わない（`ui/cli/skill/SKILL.md` に書く）。登録したパスは、エージェントにそこを触ってよいと許すものではない。エージェントの作業範囲は、エージェント自身の権限の設定で決まる。
  - **`kisui db open|refresh|export|history|page|view|result|elevate-end`（#516。`ui/gui/src/features/db/dbCommands.ts`）**：Database tab の画面の操作。serve は変えない。名前は `db.open`・`db.refresh`・`db.export`・`db.history`・`db.page`・`db.view`・`db.result`・`db.elevateEnd`（Command の id と同じ）。`tab` は Tab の id か名前（Database tab でなければ断る）。`db.elevate` と `db.tree` は作らない。届く範囲は `kisui tab` と同じ（Database tab は手元の PC の Tab）。`db.export`・`db.history` は結果と履歴を返すので、リモートの Machine の Pane には「操作のたびに聞く」Pane がある間は通さず、エージェントの権限が none の接続には、手元の PC の Pane にも通さない。
  - **`kisui pane focus|swap|zoom|resize`（#513。`ui/gui/src/features/workspaces/paneCommands.ts`）**：Pane は Terminal tab（その Machine の serve のワークスペース）の中のもので、フォーカスと表示と配置は Window が持つので、`window.run` で頼む。serve は変えない。`pane` は Pane の id か名前、`machine` は `--machine` と同じ名前（省くと頼んだ Pane の Machine）。
    - `pane.focus` `{pane, machine?}` → `{id}`（Command `pane.focus` の行き先。その Pane の Terminal tab を表示し、その Pane にキーを向ける。隠している Pane なら、先に戻す）。`pane.swap` `{pane, machine?, dir}` → `{id, moved}`（Command `pane.swap`。隣が無ければ `moved` は偽。キーは動かさない）。`pane.zoom` `{pane, machine?}` → `{id, zoomed}`（Command `pane.zoom`。切り替え。その Pane の Terminal tab で、キーを向けている Pane だけを出す。Pane が 1 つだけなら断る）。`pane.resize` `{pane, machine?, dir, steps}` → `{id, moved}`（Command `pane.resize`。`dir` に面した境界を、リサイズモードのキーの 1 回分（`SPLIT_KEY_STEP`。節の幅か高さの 2%）の `steps` 回（1 から 50）分、その向きへ動かす。その向きに境界が無ければ、反対側の境界をその向きへ動かす（`grid.ts` の `borderToward`）。動かせなければ `moved` は偽。隠している間は断る）。
    - **届く Pane**：`kisui pane send` などと同じ。Window は、頼んだ Pane の serve を名乗って Pane の一覧（`list`）を `--machine` と同じ中継（`sessions/paneRelay.ts` の `relay`）で聞き、その中の id か名前で Pane を決める。Machine の決まり（`allow_pane_to`・手元の PC への許可）は中継が、`[server] pane_reach` は、相手の serve が一覧を絞ることで効く。届かない Pane は、無い Pane と同じ文で断る。
    - **キーの行き先**：`pane.focus` は人のキーを向けるので、リモートの Machine の Pane からは、Machine の Dialog の `p` で許している間か、キーが今その Machine の Terminal tab に向いていて、行き先の Pane もその Machine の Terminal tab にあるときだけ通す（`workspace.show` と同じ。`tabCommands.ts` の `keysOnMachine`）。`pane.swap`・`pane.resize`・`pane.zoom` は、キーの行き先を変えないので、この確認をしない（`pane.zoom` は、その Terminal tab でキーを向けている Pane だけを出す）。
  - **`kisui browser`（#515。`ui/gui/src/features/browser/browserCommands.ts`）**：`tab` は `kisui tab` と同じ探し方（id か名前）で、Browser tab でなければ断る。内蔵ブラウザを使わない設定のときは、どれも断る。
    - `browser.new` `{url?, private?}` → `{id}`（頼んだ Pane の Terminal tab がある Workspace に足す）。`browser.url` `{tab, url}`、`browser.back`・`browser.forward`・`browser.reload`・`browser.stop`・`browser.close`・`browser.external`・`browser.bookmark`・`browser.devtools`・`browser.login` `{tab}` → `{id}`、`browser.rename` `{tab, name}` → `{id}`、`browser.copyUrl` `{tab}` → `{id, url}`、`browser.find` `{tab, text}` → `{id, found}`、`browser.bookmarks` `{}` → `{bookmarks: [{url, title}]}`。URL は、`kisui open` と同じ形（ホストのある http か https。ユーザー名とパスワードを含まない。4096 バイトまで）だけ。ページへの操作は、Dialog の行と同じ `whyNot` の決まりで、今できないときは理由で断る。
    - **届く Browser tab**：手元の PC の Tab として、`windowReachAllowed` で決める。リモートの Machine の Pane は、`p` で許している間だけ（`new`・`bookmarks` も）。許している間でも、URL を開く頼み（`new` に URL・`url`・`external`）、人が続きを行う画面を開く頼み（`devtools`・`login`）、人の手元の情報を返す頼み（`copy-url`・`find`・`bookmarks`）は、手元の PC に「操作のたびに聞く」Pane があるうちは、リモートの Machine には通さない。人のキーの行き先が変わるのは手元の PC の Tab へだけで、リモートの Machine が届くのは許している間だけ。`browser.new` は、念のため `keysMayMove`（行き先は手元の PC）を通す。
  - **`kisui machine`（#514。`ui/gui/src/features/sessions/machineCommands.ts`）**：Machine の一覧と、Machines の Dialog（リーダーの `m`）の `a`・`n`・`d`・`x`・`r`・`t` と同じ操作。`machine` は Machine の名前（`--machine` で選ぶ名前。手元の PC は `local`）か ssh の行き先（名前で探し、無ければ ssh の行き先で探す）。できるかの決まりは Dialog と同じ（`machineList.ts` の `canDo`）で、書き先も Dialog と同じ `config.local.toml`（「ローカル」のターミナルの始め方は `[server]`）。`config.toml` にだけある Machine は、理由を付けて断る。
    - `machine.list` `{}` → `{machines: [{name, ssh?, connected, status, terminalTabs, fixed?}]}`（Dialog の順。`ssh` は手元の PC には無い。`status` は Dialog の行のつながりの 1 行）。`machine.add` `{ssh, name?}` → `{name}`（`long`。足す Dialog と同じく、つないでから書く。kisui を入れるかと ssh の質問は Window が人に聞く。つなげない・取り下げられたら、書かずに切る）。`machine.rename` `{machine, name}` → `{name}`（空の名前で ssh の行き先に戻す）。`machine.remove` `{machine}`・`machine.disconnect` `{machine}`・`machine.reconnect` `{machine}` → `{}`。`machine.terminal` `{machine, startDir?, shell?, unsetStartDir?, unsetShell?}` → `{startDir?, shell?}`（何も付けなければ読むだけ。付けた項目だけを変え、ほかは今の値のまま。`unset…` はその項目を消す。値と `unset…` の両方は断る）。
    - **受ける Pane**：どれも `remote` を付けない（手元の PC の Pane の頼みだけを受け、ほかは `createWindowRun` が断る）。Machine の接続先・ssh・`config.local.toml` を変え、接続を切れるので、リモートの Machine の Pane から頼めると、接続先をすり替える・手元の PC の設定を書き換える抜け道になる。`allow_pane_to` があっても、Dialog の `p` で許している間でも断る。一覧も、手元の PC の ssh の行き先を教えるので同じ。Dialog の `p`・`P`（手元の PC の Pane の操作を、時間を決めて許す・終える）には CLI を作らない（許すのは Window の前の人だけ）。
  - **`kisui sidebar`・`kisui scale`・`kisui notice`・`kisui mascot`・`kisui clipboard history`・`kisui proxy panel|close|stop|hold`（#517）**：Window 全体に効く Command と、クリップボードの履歴と、Tab をプロキシに通す操作。どれも `remote` を書かず、手元の PC の Pane の頼みだけを受ける（リモートの Machine の Pane からは `windowRun.err.localOnly` で断る）。
    - **Window 全体の Command（`ui/gui/src/features/commands/globalCommands.ts` は sidebar・scale、`noticeCommands.ts` は notice.*、`ui/gui/src/features/mascot/mascotCommands.ts` は mascot.*）**：相手を指す引数は無いので、キー操作と同じ `runCommand` に渡す。キー操作では Notice に出す「できない」は、先に確かめて断る。`sidebar.toggle` `{}`・`scale` `{action: "in"|"out"|"reset"}`（Browser tab を出している間は、そのページの大きさ）・`notice.update` `{}`（新しい版が無ければ断る）・`notice.dismiss` `{}`・`notice.focusNotified` `{}`（通知を出した Pane が無ければ断る）・`notice.openDownload` `{name}` → `{name}`（最後のダウンロードの名前が `name` と違えば開かずに断る。内蔵ブラウザのページは、開けば動くファイルを、聞かれずにいつでも最後のダウンロードにできるので、頼んだ側が開くものを名前で決める）・`notice.revealDownload` `{}` → `{name}`（どちらも、ダウンロードしたファイルが無ければ断り、開けなければ失敗を返す）・`mascot.select` `{name}` → `{name}`（Dialog を開かず、`MascotStore.choose`）・`mascot.reload` `{}`・`mascot.list` `{}` → `{current, entries: [{name, error}]}`。どれも Machine の Tab ではなく Window 全体に効き、人のキーの行き先を変えるもの（`sidebar.toggle` は Sidebar の中のキーをターミナルに戻し、`notice.focusNotified` は Pane にキーを向ける）、手元の PC のファイルを開くもの（`notice.openDownload`）、起動し直すもの（`notice.update`）、手元の設定に書くもの（`mascot.select`）があるので、リモートの Machine には許さない。`help.keys` は Dialog を開くだけなので CLI にしない。
    - **`clipboard.history`（`ui/gui/src/features/clipboard/historyCommand.ts`）** `{}` → `{entries: [{text, copiedAt}]}`（新しい順）。読むたびに Window で人に聞き（`clipboardPrompt.ts` の `askClipboardHistory`。OSC 5522 の読み取りと同じ Dialog を、履歴の文で出す。頼んだ Pane の Terminal tab の名前と、返す範囲（履歴に残っている文の全部。最大 20 件）も出す）、答えを覚えない。serve が待つのをやめたら（`caller.signal`）、聞くのをやめて断りにする。CLI は `long` で頼む。`kisui clipboard paste` は端末（OSC 5522）を通るのでリモートの Machine の Pane からも聞いたうえで読めるが、履歴は前にコピーした多くの文を持つので、リモートの Machine の Pane には聞かずに断る。
    - **`proxy.*`（`ui/gui/src/features/proxy/proxyCommands.ts`）**：`tab` は `kisui tab` と同じ id か名前（`tabCommands.ts` の `tabEntries`・`findTabs`）。Database tab は断る。`proxy.panel` `{tab}`・`proxy.close` `{tab}`・`proxy.stop` `{tab}`・`proxy.hold` `{tab, off?}`（入れる。`off` でやめる）→ `{id, on, holding}`。`proxy.close` と `proxy.hold` の `off` は、止めた要求が残っていれば断る（止めていた要求をそのまま流すので。人がパネルで書き換え・捨てるつもりで止めた要求を、CLI が流さない。プロキシに通した Terminal tab の中のエージェントが、自分の止められた要求を流すこともできない）。行うことはキー操作と同じ（`proxy/controller.ts` の `openPanelOf`・`closePanelOf`・`stopOf`・`holdOf`。キー操作は今出している Tab を渡す）で、キーをパネルに向ける・ターミナルに戻すのは、指した Tab が今出している Tab のときだけ。できない理由は、キー操作では Notice に、CLI では答えの `error` に出す（`ProxyFail`）。プロキシに通すと、その Tab の通信を記録し、要求を止めて書き換えられるので、リモートの Machine には許さない。
  - **届くペインの範囲（`[server] pane_reach`。`core/server/panereach.go`）**：`send`・`keys`・`read`・`close`・`list` が届くのは、頼んだペイン自身と、そのペインが作ったペイン、そのペインがさらに作ったペイン…だけ（既定の `"own"`）。人が Dialog で開いたペインと、ほかのペインが作ったペインには届かない。ペインの中のプログラムはそのマシンの利用者として動くが、ほかのペインは、それより強い立場のこと（root のシェル、別のマシンへの ssh）をしていることがある。OS は、同じ利用者のプログラムでも、ほかのターミナルにキーを入れることを塞いでいる（Linux の `TIOCSTI` の制限など）。その道を kisui が全部のペインに開け直さないよう、作った側のペインにだけ残す。「作った」は、`split`・`open-tab`（`--machine` で別のマシンに開いたものも）と、連携している shj が端末のコマンドで足したペイン（その shj が動いているペインが作ったものとして数える）。ターミナルは、作られるときに系譜（作った側をさかのぼった並び。`terminal.ancestors`）を持ち、そのあとは変わらない（途中のペインが閉じても、その先には届く。引き継ぎでも渡す）。ペインは `{server?, pane}`（`paneOrigin`。`server` はその serve の `serverId`、無ければ受け取った serve 自身）で、マシンをまたいで見分ける。届かないペインは `list` に出さず、指されたら、無い名前と同じ文で断る（届かないペインがあるかを教えない）。`[server] pane_reach = "all"` なら、そのマシンの全部のペインに届く（serve は使うたびに設定を読み直す。読めない間は `"own"`）。系譜の渡し方：`pane.open` と `pane.relay`（`open-tab`）の `ancestry` に、頼んだペインの系譜と頼んだペイン自身（どれも自分の `serverId` 付き）を入れ、GUI はそれを `workspace.create` の `ancestry` にそのまま渡す。`pane.relay` には頼んだペインの id（`pane`）も入れる。GUI は `pane.run` に `from` `{server, pane}` を付ける。`server` は、GUI が頼みを送ってきた接続の `session.hello` の `serverId` から決め、通知に書いてある値は使わない（`paneRelay.ts` の `callerOrigin`）。`serverId` は serve が自分で言う値なので、ssh 先の serve の `serverId` が、つないでいるほかのマシンのものと同じなら、GUI は `from` も `ancestry` も付けない（ほかのマシンのペインになりすませないよう、どこにも届かせない。手元の PC の serve は信頼するので、いつも付ける）。相手の serve は、`from` が指したペインの系譜にあるときだけ通し、`from` が無い（古い GUI）なら、どのペインにも届かせない。自分のマシンを `--machine` で指した頼みは、`from` の `server` が自分の `serverId` なので、自分のペインからの頼みと同じに扱う。`ancestry` は頼んだ serve が作る値で、ssh 先の serve は好きに書けるが、効くのは「書かれたペインから、新しく作ったタブに届く」ことだけで、ほかのペインには届かない。
  - **ペインの持ち方**：ペインは、開かせた shj の持ち物で、`Workspace.extras`（`{id, kind, path, mime, size}`）で届く。`id` は `x1`・`x2` … で、ターミナルの `t…` と混ざらない。`kind` は `"video"`・`"image"`・`"pdf"`（画像と PDF は動画と同じ道で、下の「画像と PDF のペイン」）。`path` は `kisui serve` があるマシンの絶対パス、`mime` は種類ごとの拡張子（`core/server/filekind.go` の `fileKinds`。動画は `.mp4`・`.m4v`・`.mov`・`.webm`・`.ogv`・`.mkv`）から決めた型、`size` は開いたときの大きさ。GUI は、中身を WebView に渡すときの型（Blob の type）を `mime` のまま使わず、`kind` と `path` の拡張子から自分で決める（`features/terminal/media.ts` の `fileMime` と `FILE_MIME`。表は `fileKinds` と同じ）。拡張子がその種類のものでないとき（`kisui open` が中身から種類を決めたファイル）だけ `mime` を見て、その種類の型のどれかならそれにする。どちらでも決まらなければ、中身を取らず、ペインに理由を出す。`media.read` の返事の `mime` は使わない。変わると `workspace.changed` の `updated` で届く。名乗りの接続が切れたら（shj が終わった）、その shj のペインは全部消える（ターミナルのペインと同じ）。
  - **画像と PDF のペイン**（`ui/main-window/content/media/FileView.tsx`）：`path`・`mime`・`size` は動画と同じで、`media.read` で取る。拡張子と大きさの上限は `core/server/filekind.go` の `fileKinds`（画像 64 MiB：`.png`・`.jpg`・`.jpeg`・`.gif`・`.webp`・`.avif`・`.bmp`・`.svg`。PDF 128 MiB：`.pdf`）で、GUI の上限は `features/terminal/media.ts` の `MAX_BYTES`（同じ値）。種類を足すには `fileKinds`・`MAX_BYTES`・`FILE_MIME`・`FILE_LABEL`・`FileView.tsx` の本文に 1 つずつ足す。画像は `<img>`、PDF は WebView の PDF 表示（`<iframe>`）で出す。WebView が PDF を表示できない環境（WebKitGTK＝Linux）は、`navigator.pdfViewerEnabled` が偽なので、ペインに「この環境では PDF を表示できない」と理由を出す（pdf.js は入れない。必要になったら `FileView.tsx` の本文だけ替える）。
  - **開く**：shj の `core` の `OpenFile` が、動画の拡張子で、かつ名乗りが通った shj（`core.VideoOpener`。TUI の `App.OpenVideo`）なら、ファイルを読まずに `ctl.PaneRequest` の `{op: "open", kind: "video", path}` を送る（`:open`・ツリー・パレットなど、ファイルを開く道は全部ここを通る）。返事は `id`。`kisui serve` は `path` が絶対パスで、動画の拡張子の通常ファイルのときだけ受ける。ペインは種類ごとにワークスペースに 1 つで、同じ種類が開いてあれば（ほかの shj が開かせたものでも）新しいペイン（新しい `id`）と入れ替える（開くたびにペインが増えないように。同じ動画ならペインを作り直して頭から再生する）。ペインの数に上限は無く、自動で置く場所のペインが小さすぎて分けられなければ `ok: false`（shj は状態行に出す）。`workspace.changed` のあとに `pane.show` `{workspaceId, extraId}` を送る。`op: "show"`・`"close"` はペインの `id` にも効く（`send`・`tail` はターミナルだけ）。
  - **中身**：`media.read` `{workspaceId, id, offset?, length?}` → `{mime, size, data (base64), eof}`（→ shj）。`blob.get` と同じ形で、1 回に返すのは 4 MiB まで、大きさは読むたびに調べる。`kisui serve` が読めるのは今 `extras` にあるペインのファイルだけで、ほかの `id` は `not_found`。ssh の向こうの動画も、shj との同じ接続の上で GUI に届く（別のポートは要らない）。
  - **URL のクリック（#47）**：ターミナルに出た URL のクリック（`cmd + click`・`cmd + shift + click`。macOS 以外は ctrl）は GUI の中で済み、`serve` を通らない。どちらも、内蔵ブラウザを有効にしていれば今のワークスペースの新しいタブ（#203）、無効なら手元の外部ブラウザ（OS 既定のブラウザ）で開く。`cmd + option + click`（macOS 以外は `ctrl + alt + click`。shift を足しても同じ）は、いつも外部ブラウザで開く。リモートのマシンの localhost 系の URL は、下の「ブラウザの URL を開く」と同じに `kisui relay` の中継越しの URL で開く。
  - **閉じる**：GUI のペインの × と `Cmd+W` は `extra.close` `{workspaceId, id}` → `{}`（→ shj）。shj からも `op: "close"` で閉じられる。GUI は送ったあと、`shj` の一覧から消えるまでそのペインを並べ直さない。
  - **GUI の側**：ペインはターミナルと同じ木に入る（`features/terminal/group.ts`・`TerminalGrid.tsx`。タブにはしない）。`pane.show` の `extraId` が来たら、隠していれば戻し、そのペインにキーを向ける。ツリーで押したファイルの `shj.open` の返事は、その間に動画のペインが出ていたら、shj のペインにキーを奪い返さない。`Ctrl+Shift+M`（隠す）と `Ctrl+Shift+矢印`（隣へ）はターミナルのペインと同じに動画のペインにも効く。
  - **再生**（`features/terminal/media.ts`・`VideoView.tsx`）：WebView の `<video>` に範囲を指して渡す道（独自のスキームや Service Worker）が使えないので、`media.read` を `eof` まで繰り返して 1 つの `Blob` にして渡す。取る前に `size` を見て、512 MiB を超える動画は取らず、ペインにその理由を出す。キーはペインにキーが向いているときだけ受け（空白・`k` は再生と停止、`←`・`→` は 5 秒、`j`・`l` は 10 秒、`m` は消音）、Ctrl・Alt・Meta を押したキー（GUI のショートカット）は止めない。WebView が対応していない形式（WebKit の `.mkv` など）は「再生できません」と出す。
  - **名乗っていない shj**：`VideoOpener` を持たないので、今まで通り（動画のペインは使わない）。
  - **ブラウザの URL を開く（#96。内蔵ブラウザのペイン #556 は外した）**：名乗りが通った shj の `App.OpenURL`（shj の PR を開く操作などが通る）と `kisui open <URL>` は、`ctl.PaneRequest` の `{op: "open", kind: "browser", url}`（`kisui open` は `panecmd.Request` の `open`）を送る。`kisui serve` は `url` が http か https で、host があり、ユーザー名・パスワードを含まず、制御文字を含まず、4096 バイト以下のときだけ受ける（ほかは断る）。ペインは作らず（`extras` に入らない。返事の `id` は空）、GUI に通知 `browser.open` `{workspaceId, url}` を送る。通知を送る GUI（持ち主）がつながっていなければ、`ok: false`（`no GUI is connected to open the URL`）で断る。GUI は通知を受けて、内蔵ブラウザを有効にしていればそのワークスペースの新しいタブで（#203。browser-and-proxy.md の「URL を内蔵ブラウザのタブで開く」）、無効なら手元の外部ブラウザ（OS 既定のブラウザ。殻の命令 `open_url_external`）でその URL を開く。URL が localhost 系（`localhost`・`127.0.0.1`・`::1`・`0.0.0.0`・`*.localhost`）で、通知が来たのがリモートのマシンのときは、GUI がそのマシンに `kisui relay` を張って（#127。取り決めは relay.md）手元の `127.0.0.1:<手元のポート>` で待ち受け、`http://127.0.0.1:<手元のポート>/…` の URL を開く。`kisui relay` はマシンごとに 1 本、待ち受けはマシンと URL のポートごとに 1 つで、使い回し、アプリを終えるまで残す。設計は browser-and-proxy.md の「GUI の外部ブラウザ」。

- **ペインの中のコマンド（`kisui open`。#20）**：ペインの中のシェルからも、ターミナルでないペインを開ける（`kisui open <ファイル|URL>`）。shj は要らない。kisui-terminal 自身のもので、shj との取り決め（[protocol.md](../protocol.md)）には入らない（`core/panecmd`）。
  - **見つけ方と名乗り方**：`kisui serve` は、始めるどのターミナルにも、`KISUI_SOCKET`（`serve-primary.rpc` の絶対パス）・`KISUI_PANE`（そのターミナルの `termId`）・`KISUI_PANE_TOKEN`（そのターミナルだけの 128 ビットの乱数）を渡す。コマンドは `serve-primary.rpc` につなぎ、1 行の JSON `{cmd, pane, token, target?}` を送り、返事 1 行 `{ok, error?, code?, id?}` を受けて切る。`kisui serve` は `cmd` があるかで shj の行（名乗り・`ctl.PaneRequest`）と分ける。`pane` が生きているこの serve のターミナルで、`token` がそのターミナルのものと合うときだけ受け、合わなければ `{ok: false, code: "not-in-pane"}`。秘密は `server.handover` で次の serve に渡す（古い serve から引き継いだターミナルには無いので、そのペインでは使えない）。**守らない範囲**：秘密は、どのペインからの頼みかを見分けるためのもので、同じ OS ユーザーのプログラムを締め出す鍵ではない（そのプログラムは、ペインの中のプロセスの環境変数から秘密を読める）。shj の行（名乗りと `ctl.PaneRequest`。`termId` と shj の pid で確かめる）は秘密を求めないので、ペインの外のプログラムでも、連携している shj の `termId` と pid が分かればペインを足し、文字を送り、出力を読める。Dialog が使う `serve.rpc`（`session.hello`）も、つないだ相手が Dialog かどうかを確かめない。どれも、ソケットの置き場（0700）に入れるのは同じ OS ユーザーだけ、という OS の権限に任せている。守るのはほかの OS ユーザーからで、同じ OS ユーザーのプログラムからは守らない（DB の権限も同じ。`docs/database.md`）。
  - **断れる相手**：ソケットは 0700 のディレクトリの中の 0600 なので、ほかのユーザーはつなげない。同じユーザーの、ペインの外で始まったプロセスは秘密を知らない（`KISUI_*` が無ければ `kisui open` はつなぐ前に断る）。同じユーザーはプロセスの環境を読めるので、これは鍵ではなく「ペインの中から使う」ための区切り。ssh の先のペインでは、そのマシンの `kisui serve` に同じ形で話す（GUI と同じ接続でペインが出る）。
  - **`open`**：`target` は http か https の URL（ペインは作らず、GUI の手元のブラウザ（内蔵ブラウザのタブか外部ブラウザ）で開かせる。受ける URL は上の「ブラウザの URL を開く」と同じ）か、絶対パスのファイル（`kisui open` が相対パスを今の cwd から絶対パスにする）。`<scheme>://` の形でほかのスキームなら断る。ファイルの種類は拡張子（`fileKinds`）で決め、合わなければ頭の 512 バイト（`http.DetectContentType`）がどれかの種類の `mime` のときその種類にする。大きさの上限・ペインが種類ごとに 1 つで同じ場所で入れ替わること・足す場所（Window が決める）・`pane.show` は shj の `open` と同じ（同じ種類なら、shj が開かせたペインとも入れ替わる）。
  - **ペインの持ち方**：ペインの中から開いたペインはワークスペースの持ち物で、shj が終わっても消えない。GUI の `extra.close` かワークスペースを閉じるまで残る（shj は自分が開かせていないペインを `close` できない）。`Workspace.extras` には、shj のペインと合わせて開いた順（`id` の番号の順）に並ぶ。
  - **コマンドの形**：ペインの中で使うコマンドは `kisui <コマンド>` か、種類ごとに `kisui <種類> <コマンド>`（`kisui pane split` など）の 2 段に置く。`ui/cli/main.go` の `commands` に足すと `kisui --help` の一覧にも出る。serve との話し方は `panecmd.Request` の `cmd` を足す。
  - **`update`（`kisui update`。#94）**：アプリに新しい版を今すぐ調べ直させる。serve は `update.check` `{id}` を GUI（owner）に通知し、GUI の `update.result` `{id, status, current?, version?, error?}`（GUI → serve の通知）を待って、`Reply.update`（`panecmd.UpdateResult`）として `kisui update` に返す。`status` は `available`（新しい版がある。`version` が新しい版、`current` が今の版）・`latest`（最新。`current`）・`manual`（自動更新を持たない版）・`failed`（調べられなかった。`error`）。調べるのも知らせを出すのも GUI（殻の `update_check_now`。起動時の `update_check` と同じ updater を使い、`UpdateBar` の知らせを「あとで」で閉じていても出し直す）で、serve は取り次ぐだけ。ssh 先の serve も同じ道で、手元の GUI が調べる（owner の GUI が `update.check` を受ける）。待つのは 8 秒まで（`panecmd.Timeout` より短い）で、答えが来なければ断る（知らせはあとから出ることがある）。GUI がつながっていなければ断る。待つ間は引き継ぎの読みロックを手放す（`paneCmdConn` が行い、`paneCmd` は `windowWaiting` を返すだけ）。shj との取り決めには入らない。
  - **DB（`kisui db`。#382）**：コーディングエージェントが、設定の DB の接続を使う（接続の一覧・スキーマ・SQL の実行・DB のタブの入力欄に SQL を書く）。頼みの形と権限の扱いは、下の「DB（MySQL / PostgreSQL）」の「ペインの中のコマンド」。
  - **通知とクリップボード（`kisui notify`・`kisui clipboard copy`・`kisui clipboard paste`。#22）**：serve を通さず、ペインの端末（`/dev/tty`）に kitty の取り決めを書く（`ui/internal/kittyterm`）。通知は OSC 99（`e=1` で文を base64 にした題名）、クリップボードは OSC 5522（`text/plain` だけ。書き込みは `type=write`・`wdata`、読み取りは `type=read`）。serve はペインのバイト列をそのまま GUI に流し、GUI の coneko-term がすでにこれを OS の通知とクリップボードにつなぐ（読み取りは `ClipboardDialog` で毎回聞く）ので、GUI と serve に足すものは無く、ssh 先のペインでも同じに動く。答え（書き込みの `status=DONE`、読み取りの `OK`・`DATA`・`DONE`、断りの `EPERM` など）は、端末の行の編集とエコーを止めて読む（シェルにも画面にも出さない）。Ctrl+C は効くまま。答えを待つのは、書き込みで 10 秒、読み取りで 5 分（ユーザーが答えるのを待つ）。ただし `copy` は、端末が行を待っていない（shj のような全画面のプログラムが、端末をキー 1 つずつで読んでいる）ときは、書くだけで答えを待たない（そのプログラムが `pbcopy` を呼んだとき）。待つと、プログラムと同時に端末を読むことになり、プログラム宛てのキーを取るうえ、端末の設定を変えたせいでプログラムの読み取りが何も無いまま返り、プログラムが入力の終わりと見てキーを読まなくなる。答えはプログラムに届く。OSC の答えを解析するプログラム（shj。Bubble Tea が知らない OSC として捨てる）では何も起きないが、解析しないプログラムでは、答えの `ESC ] 5522;type=write:...` がキーの入力として混ざる。serve のペインの coneko-term（`term.attach` の書き出しのため）は端末への返事を捨てるので、答えは GUI からの 1 回だけ。書き出しには問い合わせが入らないので、つなぎ直しても通知や読み取りの頼みはもう一度出ない。kitty の取り決めには頼みの取り消しが無いので、`paste` を Ctrl+C で止めた（か待ち切った）あとも GUI の「クリップボードを読ませますか」の Dialog は残る。そこで「読ませる」を押すと、答え（クリップボードの中身の base64 を含む OSC 5522）は端末の設定を戻したあとに届き、シェルに入力として入って画面に出る（改行は無いので実行はされない）。直すなら GUI の側（そのペインのキー入力で Dialog を閉じる、など）。
  - **PATH**：`kisui serve` は版によらないフォルダ（下の 4b）をペインの PATH の先頭に足す。その中の `kisui` は、今動いている serve の実行ファイルへのリンク（Nix のパッケージは `kisui` を PATH に出さないため）。版によらないフォルダを使えないときは、自分の実行ファイルのフォルダを足す（AppImage・.app・ssh 先のキャッシュは同梱の shj と同じフォルダ）。


### 文字のペイン（試作）

shj の編集画面を GUI で描く計画の、スクロールの試作。ファイルを読むだけで、編集はできない。`kisui open --text <ファイル>` でだけ開き、ヘルプと README には出さない。本番の shj の画面を作るときに、置き換えるか消す。

- **持ち主**：スクロールの位置は GUI が持つ（WebView のスクロール。ピクセル単位）。文字・色・インデントの線は shj が作る。kisui serve は、間をつなぐだけで、shj の答えの中を読まない。
- **ペイン**：`Workspace.extras` の `kind: "text"`。ほかの種類と同じく、ワークスペースに 1 つで、次のファイルを開くと入れ替わる。古い Window は知らない種類なので、「開けません」と出す。
- **shj**：ペイン 1 つにつき、`shj --text-view <ファイル>` を 1 つ動かす（取り決めは [kisui-shj-protocol.md](../../apps/shijimi-editor/docs/design/kisui-shj-protocol.md) の「行を渡す口（試作）」）。最初の要求で始め、ペインかタブを閉じたとき、10 分のあいだ要求が無いとき、serve が終わるときに終わらせる。終わったあとに要求が来たら、始め直す。

| メソッド | 向き | パラメータ → 結果 |
| --- | --- | --- |
| `text.open` | → serve | `{workspaceId, id}` → `{total, cols, colors}`。全体の行数、いちばん長い行の桁数、色の名前 → `#rrggbb` |
| `text.lines` | → serve | `{workspaceId, id, from, to}` → `{from, rev, lines: [{t, g?, cut?}]}`。行 `[from, to)`。`t` は `[色の名前, 文字]` の並び、`g` はインデントの線の桁、`cut` は長すぎる行の終わりを省いた印 |
| `text.changed` | ← GUI | 通知 `{workspaceId, id, rev}`。前に渡した行が古くなった（色が付いた）。GUI は前の行を出したまま、取り直す |

- **GUI の側**（`ui/gui/src/features/text-view/`・`ui/gui/src/ui/main-window/content/text/`）：50 行のかたまりで持つ。見えている所、進む先の 1500 行、戻る先の 500 行の順に頼み、同時に頼むのは 4 つまで。DOM は見えている所の周りだけに作る。まだ届いていない所は、行番号だけを出す。
- **見出しの数字**：スクロールが止まるたびに、更新の回数（1 秒あたり）・いちばん長い間隔・行が間に合わなかった回数・最後の取り寄せにかかった時間を出す。
- **しないこと**：Detached Window では出せない（理由を出す）。10 MB を超えるファイルは開かない。20,000 行を超えるファイルには色が付かない（どちらも今の shj と同じ）。ファイルが変わっても読み直さない。
- **試し方**：`nix develop --command scripts/try-text-pane.sh [ssh の行き先]`。普段の kisui-terminal と分けて起動する。

### ファイルのツリー

GUI は複数のワークスペースのツリーを（開閉の状態を持って）並べるので、`core` の `Explorer`（TUI の 1 つの木）とは別に、状態を持たない取得の API にする。開閉とスクロールの位置は GUI が持つ。

| メソッド | 向き | パラメータ → 結果 |
| --- | --- | --- |
| `tree.list` | → shj | `{workspaceId, path ("" = ルート)}` → `{entries: [{name, kind: "file"\|"dir"\|"symlink", target?, size?, git?: "M"\|"A"\|"D"\|"R"\|"?"\|"!"\|"U", gitChildren?: bool}], truncated?, rev}`（`rev` はツリー専用の版で、`tree.changed` のあとの取り直しで古い返事を捨てるのに使う）。1 階層だけ（フォルダを開いたときに取る）。`.gitignore` で無視されているものは `git: "!"`。順番は TUI のツリーと同じ（フォルダが先）。5000 件で切る |
| `tree.watch` | → shj | `{workspaceId, paths: [...]}` → `{}`。GUI が開いているフォルダを教える。サーバーはそこだけ監視する（`watch.go` と同じ仕組み） |
| `tree.changed` | ← GUI | 通知 `{workspaceId, paths: [...], rev}`（`rev` は `tree.list` と同じ版。これより古い `tree.list` の返事は捨てる）。そのフォルダの中身が変わった。GUI は `tree.list` を取り直す |
| `git.status` | → shj | `{workspaceId}` → `{branch, marks: {"path": "M"}, rev}`（`rev` は git 専用の版で、`git.changed` との前後の判定に使う）。全体の印。印は、サイドバーが相手にしている shj が知らせる `PrimaryFile.git` から作る（kisui は git を動かさない。shj がいなければ印は無い）。フォルダの印は `gitChildren` を使って GUI が求める |
| `git.changed` | ← GUI | 通知 `{workspaceId, branch?, marks?: {"path": "M"\|null}, rev}`（`rev` は `git.status` と同じ版）。変わった分だけ（`null` は印が消えた） |
| `tree.create` | → shj | `{workspaceId, path, kind: "file"\|"dir"}` → `{}` |
| `tree.rename` | → shj | `{workspaceId, from, to}` → `{}`。ディスクの上で移すだけ（開いているファイルの付け替えは、そのファイルを開いている `shj` が自分で追う） |
| `tree.delete` | → shj | `{workspaceId, path}` → `{}`。GUI が確認してから送る（TUI の `yesNo` と同じ流れ） |

- パスはワークスペースのルートからの相対パス（`/` 区切り）。ルートの外へ出る（`..`、ルートの外を指すシンボリックリンクの先）パスは `denied`。
- ファイル名が UTF-8 でないときは、`name` の不正な部分を `�` に置き換え、元のバイト列を `nameRaw`（base64）で足す。
- 印の文字：`M` 変更、`A` 追加、`D` 削除、`R` 名前変更、`?` 追跡していない、`U` 衝突（マージ中）、`!` `.gitignore` で無視。`.git` は一覧に出さず、`tree.create` / `tree.rename` / `tree.delete` でも触れない（`denied`）。
- GUI でファイルの行を押す（Enter・Space でも）と、サイドバーが相手にする shj があれば `shj.open`（「ペインの shj」の節）を送る。ツリーはワークスペースに shj がいるときだけ出すので、`shj.open` が通ったら、その shj のペイン（`primaryShj.pane`）を active にしてキーをそこに向ける。断られたら（`denied`・`not_found` など）、帯を押して移れなかったときと同じ所に「<path> を開けませんでした（理由）」を `role="alert"` で出す。ワークスペースを移している途中（`workspace.focus` の返事待ち）は送らない（移った先のワークスペースの shj で開くため）。サイドバーが相手にする shj が出しているファイル（`primaryShj.file`）がルートの中なら、その行を強調する（`ui/gui/src/features/file-tree/model.ts` の `rowAction`・`relativeIn`）。
- GUI でツリーの行を右クリックすると、メニューを出す（`ui/gui/src/features/file-tree/menu.ts`・`TreeMenu.tsx`）。ファイルは「名前をコピー」「相対パスをコピー」「絶対パスをコピー」「名前の変更」「削除」、フォルダはそれに「新しいファイル」「新しいフォルダ」「ここへ移動」を足す。新規・名前の変更は、ワークスペースのフォルダからのパスを入れる Dialog（`tree.create`・`tree.rename`。新しいファイルは作ったら `shj.open` で開く＝TUI の `a` `A` `r` と同じ）、削除は確認の Dialog（`tree.delete`。TUI の `d` と同じ）。断られたら Dialog を開いたまま理由を出す。
- 「ここへ移動」は、そのワークスペースのフォーカスしているターミナルのペインに `term.cd`（`workspaceId` 付き）で `cd -- '<絶対パス>'` を送る（フォルダはそのペインの cwd から求まるので、シェルが `cd` すればツリーも切り替わる）。パスの引用と、入力の途中の行を消す処理は shj がする。シェルのほかにプログラムが動いているときは `busy` で断られ、GUI は理由を出して何もしない。

### DB（MySQL / PostgreSQL）

`kisui serve` が、自分の動くマシンから DB に接続して SQL を実行する（#345）。スキーマの一覧と、接続ごとの SQL の履歴も返す（#346）。Dialog（Tauri）ではなく `kisui serve` が接続するのは、`kisui serve` が ssh の先のマシンでも動くから：そのマシンからしか届かない DB にも、トンネルを作らずにつながる。`capabilities` に `db` がある `kisui serve` だけが受ける。実装は `core/server/db.go`（要求）・`core/db`（接続・パスワード・SQL の実行・スキーマの一覧・履歴）・`core/config/db.go`（設定）。利用者向けの説明は `docs/database.md`。

| メソッド | 向き | パラメータ → 結果 |
| --- | --- | --- |
| `db.connections` | → shj | `{}` → `{connections: [{name, variant, kind: "postgres"\|"mysql", host, port, user, database, readOnly, human: {permission, run, elevate?, elevated?}, agent: {permission, run, propose, user, elevate?, elevated?}}], problems: [...]}`。そのマシンの設定の `[[db.connections]]`。`human` と `agent` は、人とコーディングエージェントがその接続にしてよいこと（下の「権限」）で、`readOnly` は `human.run` が `"read"` か。環境の変種のある接続は、変種ごとに 1 つ（`name` が同じで `variant` が違うものが、設定に書いた順に続く。`host` などは変種のもの）。変種の無い接続の `variant` は `""`。パスワードは入らない。`problems` は設定の間違い（「ファイル: キー: 理由」の文。`kisui serve` の `ui-language` の言葉）で、間違いのある接続は `connections` に入らない |
| `db.query` | → shj | `{connection, variant?, sql, password?, maxRows?, offset?, orderBy?, desc?, rerun?, schema?, tab?, loginKept?, queryId?, actor?}` → `{columns: [{name, type, kind: "number"\|"boolean"\|"binary"\|"text"}], rows: [[string\|null, ...]], rowCount, truncated, wrappable?, offset?, truncatedCells?, rowsAffected?, elapsedMs, loginKept?}`。`connection`（接続の `name`）と `variant`（環境の変種の名前。変種の無い接続では省く）の指す接続に `sql` を 1 つ実行する。`offset`（#373）を付けると、結果の続きのページを読む（下の「ページ送り」）。`orderBy`（結果の列の位置。1 が最初の列）と `desc`（#377）を付けると、その列で並べ替える（下の「並べ替え」）。`rerun` は、前に実行した SQL を読み直すだけの実行（履歴に残さない）。`schema`（#378）は、スキーマを書かない名前を先に探すスキーマ（下の「既定のスキーマ」）。`tab` と `loginKept` は、`SET` のあとにログインを残すためのもの（下の「`SET` のあとのログイン」）。`actor` は誰の要求か（下の「権限」）。断られ方は下 |
| `db.cancel` | → shj | `{queryId}` → `{}`。`queryId` を付けた、動いている `db.query` を取り消す。DB にその SQL を止めさせ、その `db.query` は `db_error`（`kind` は `cancelled`）で返る。動いていなければ `not_found` |
| `db.releaseLogin` | → shj | `{tab}` → `{}`。DB のタブを閉じたので、`db.query` の `tab` に残したログインを切る（下の「`SET` のあとのログイン」）。残していなければ何もしない |
| `db.schema` | → shj | `{connection, variant?, password?, queryId?, actor?}` → `{schemas: [{name, tables: [{name, kind: "table"\|"view", columns: [{name, type}]}]}], defaultSchema: string\|null, truncated}`。接続のスキーマ・テーブル（ビューを含む）・列の一覧を 1 回で全部返す（#346）。ログイン・パスワード・取り消し・断られ方は `db.query` と同じ（`password_required`・`db_error`・`not_found`・`busy`）。ただし権限の `denied` は無い（実行の段階に関わらず読める）。履歴には残らない |
| `db.structure` | → shj | `{connection, variant?, schema, table, password?, queryId?, actor?}` → `{columns: [{name, type, nullable, default}], indexes: [{name, columns: [string], unique, primary, method}], foreignKeys: [{name, columns: [string], refSchema, refTable, refColumns: [string], onUpdate, onDelete}], truncated}`。`schema` の `table`（ビューも。名前は `db.schema` の一覧のまま、引用符を付けない）の構造を返す（#379。下の「テーブルの構造」）。`capabilities` に `db-structure` のある `kisui serve` だけが受ける。ログイン・パスワード・取り消し・断られ方は `db.schema` と同じ（権限の `denied` は無い）。テーブルが無ければ `db_error`（`kind` は `query`）、`table` が空なら `invalid_params`。履歴には残らない |
| `db.history` | → shj | `{connection, variant?, limit?}` → `{entries: [{sql, at, ok, actor?}]}`。その接続（変種があればその変種）で実行した SQL の履歴を新しい順に（#346）。`limit` は返す数の上限（省くと全部。残すのは最大 1000）。DB にはつながない。`connection` が設定に無ければ `not_found`、`limit` が負なら `invalid_params` |
| `db.elevate` | → shj | `{connection, variant?, actor: "human"\|"agent", duration}` → `{connection: {...}}`。接続（の変種）の、`actor` の権限を、`duration`（`"30m"`・`"1h"`・`"1h30m"`）の間だけ強める（#383。下の「権限を時間を決めて強める」）。頼むのは Dialog だけで、`actor` は「誰の権限を強めるか」（省けない）。結果は、強めた後のその接続（`db.connections` の 1 つと同じ形）。`capabilities` に `db-elevate` のある `kisui serve` だけが受ける。その権限が強められない・時間が上限を超えるなら `denied`（`data` は `{reason: "not_elevatable"}` か `{reason: "over_max", maxSeconds}`）、`duration` の書き方が違う・`actor` が無いか知らない値なら `invalid_params`、接続が無ければ `not_found` |
| `db.elevateEnd` | → shj | `{connection, variant?, actor: "human"\|"agent"}` → `{connection: {...}}`。強めた権限を、時間の前に元に戻す（#383）。強めていなければ何も変えない（間違いにしない）。結果は、戻した後のその接続 |
| `db.remember` | → shj | `{connection, variant?, kind, host, port, user, password}` → `{remembered: boolean}`。Window が覚えている、前に入力して通ったパスワードを渡し直す（下の「パスワード」の「入力したパスワードを覚える期間」）。`capabilities` に `db-remember` のある `kisui serve` だけが受ける。`kind`・`host`・`port`・`user` は、パスワードを入力したときの、その接続の行き先（`db.connections` が返していたもの）。今の設定の接続と同じなら、人のログイン（接続の `user`）のパスワードとして覚えて `remembered` は `true`。接続（と変種）が設定に無い・どれかが違えば、覚えずに `false`（Dialog は、覚えていたものを捨てる）。DB にはつながない。`password` を省くと `invalid_params`（空文字はパスワード無しのログイン） |
| `db.propose` | ← shj（通知） | `{id, connection, variant?, sql}`。`kisui db propose`（下の「ペインの中のコマンド」。#382）：コーディングエージェントが、このマシンの接続（と変種）の DB のタブの入力欄に `sql` を書くよう頼んだ。GUI は `db.proposed` で答える |
| `db.proposed` | → shj（通知） | `{id, status?: "written"\|"declined", error?}`。`db.propose` への答え。`written`：入力欄に書いた。`declined`：入力欄に SQL があり、人が上書きを断った。`error`：書けなかった理由（GUI の言葉の文。そのまま `kisui db propose` が出す） |
| `db.proposeCancel` | ← shj（通知） | `{id}`。`db.propose` の取り下げ：`kisui serve` が答えを待つのをやめた（時間切れ・コマンドが止められた）。GUI は、人に聞いている途中なら聞くのをやめ、書かない |

- **設定**：接続（名前・種類・ホスト・ポート・ユーザー・DB 名・`read-only`・権限の名前）は、`kisui serve` が動くマシンの `config.toml`・`config.local.toml` の `[[db.connections]]`。2 つのファイルの一覧は、名前（`name`）ごとに重ねる：同じ名前の接続は `config.local.toml` の 1 件に（変種ごと）丸ごと代わり、片方にしかない接続はどちらも残る（`[[gui.machines]]` が ssh の行き先ごとに重なるのと同じ。Dialog が `config.local.toml` に 1 件書いても、`config.toml` の一覧が隠れないようにするため）。`config.local.toml` の 1 件に間違いがあっても、同じ名前の `config.toml` の接続は出さない（直そうとした設定のまま動かさない）。`[db.permissions]` は一覧ではないので、今までどおり `config.local.toml` のものが丸ごと代わる。`[server]` と違い、起動のときではなく **`db.*` の要求のたびに読む**：`kisui serve` は長く動き続け、止めるとターミナルが終わるので、止めずに接続を足せるようにする。同じ理由で、ここの間違いは `kisui serve` の起動を止めず、`db.connections` の `problems` で返す。接続の中の知らないキーも間違いにする（`read-only` を書き間違えた接続が、守られているように見えて書き込める、ということが起きないように）。
- **環境の変種**（#376）：1 つの接続に `[[db.connections.variants]]` で、同じ DB の環境ごとの行き先（`local`・`dev`・`prod` など）を書ける。変種のキーは `name` と `host`・`port`・`user`・`database`・`read-only` で、書いていないものは接続のものを引き継ぐ（`kind` は接続にだけ書く）。`core/config/db.go` は、変種を「引き継ぎを済ませた 1 つの接続」（`config.DBConnection`。`Name` と `Variant` の組で見分ける）にして返すので、`core/db` と `core/server/db.go` は、変種の無い接続と同じに扱う。
  - **指し方**：`db.*` の要求は `connection` と `variant` の組で接続を指す。変種のある接続を `variant` 無しで指す・無い変種を指すと `not_found`（どの環境かを決めずに、どれかにつなぐことはしない）。変種を知らない古い `kisui serve` は `variant` を読まないが、その `kisui serve` の一覧には変種のある接続が無いので、Dialog が `variant` を付けて送ることもない。
  - **Dialog**：接続を選ぶ Dialog は、変種ごとに 1 行（`接続 (変種)`）を出す。選ぶのは DB のタブを開くときの 1 回だけで、タブの記録（`DbRef` の `variant`）に残り、タブの中では切り替えない。
  - **変種ごとに別のもの**：履歴（下）、キーチェーンの項目（アカウントは `接続の名前/変種の名前`。変種の名前には `/` を書けないので、変種どうしでアカウントは重ならない）、Dialog で入力して覚えたパスワード。ある変種のパスワードを、別の変種の DB に送らない。
  - 変種に間違いが 1 つでもあれば、その接続は丸ごと一覧から外す（環境の半分だけが出て、それで全部に見える、ということが起きないように）。
- **権限**（#381。`core/config/dbperm.go`）：DB への操作を、人とコーディングエージェントで別々に、環境ごとに絞る。
  - **定義**：`[db.permissions.<名前>]` に `run`（実行の段階。`"none"`：しない、`"read"`：読むだけ、`"free"`：自由。必須）・`propose`（エージェントが DB のタブの入力欄に SQL を書いてよいか。省くと `false`）・`agent-user`（エージェントがログインする DB のユーザー。省くと接続の `user`）。接続と変種は `human-permission`・`agent-permission` で名前を指す（変種に書いていなければ接続のものを引き継ぐ）。`[db.permissions]` も、`config.local.toml` にあれば `config.toml` のものを丸ごと置き換える（接続の一覧とは別々に）。無い名前・間違いのある権限を指した接続は、一覧から外して `problems` で返す（設定に見えているのと違う権限で動かさない）。
  - **誰の要求か**：`db.query` と `db.schema` の `actor`。省くか `"human"` は人（Dialog は付けない）、`"agent"` はコーディングエージェント（`kisui db` のコマンド。#382）。知らない値は `invalid_params`（人として通さない）。`capabilities` に `db-permissions` の無い古い `kisui serve` は `actor` を読まずに人として実行するので、エージェントとして頼む側は、この印を確かめてから送る。
  - **判定**は `config.DBConnection.Access` の 1 か所（`core/server/db.go` は `dbManager.access` を通して聞く。時間を決めて権限を強めている間は、ここで権限を差し替える。下の「権限を時間を決めて強める」）。人は、権限があればその `run`、無ければ今までどおり（`read-only` なら読むだけ、でなければ自由）。エージェントは、権限があればその `run`・`propose`・`agent-user`、無ければ「実行しない＋入力欄に書くことは許す」。**`read-only = true` は誰にも効く**：権限が `"free"` でも `"read"` に下げる（`read-only = true` だった接続が、権限を足して書き込めるようになることは無い）。
  - **断り方**：`run` が `"none"` の `db.query` は、DB につながずに `denied`（`data` は `{actor, permission}`。`permission` は使った権限の名前で、設定に書いていなければ `""`）。`"read"` は下の `read-only` と同じく、読み取り専用のトランザクションで実行して、DB に書き込みを断らせる。文の中身を読んで断ることはしない（「INSERT だけ」「DDL を断る」は、`agent-user` に DB の `GRANT` で付ける）。`db.schema` と `db.structure` は段階に関わらず通す（データの行ではなく、テーブルと列の名前と型・インデックス・外部キーの定義だけなので）。ログインは `run` が `"free"` でなければ読み取り専用。
  - **エージェント用のユーザー**：`agent-user` が接続の `user` と違うとき、エージェントの要求はそのユーザーでログインする（`config.DBConnection.Login` が、ログイン用の `config.DBLogin` を作る。設定の `config.DBConnection` とは型が別で、`core/db` がログインとパスワード探しに受けるのは `DBLogin` だけ。PostgreSQL で `database` を書いていない接続は、接続の `user` と同じ名前の DB を開く：エージェントのユーザーの名前の DB ではなく、人と同じ DB）。パスワードは、下と同じ場所から**そのユーザーの分**を探し、接続の `user` のパスワードは試さない：キーチェーンは同じアカウントで、サービスが `kisui-terminal-db-agent`。`~/.pgpass` はユーザーで選ぶ。`~/.my.cnf` は `[client]` に `user` があってエージェントのユーザーのときだけ（`user` の無い `password` は、接続の `user` のものとして扱う）。入力して通ったものは、ユーザーごとに覚える。
  - **入力欄に書く**（`propose`）は、`kisui db propose` の頼みを `kisui serve` が確かめてから、Dialog に `db.propose` で頼む（下の「ペインの中のコマンド」）。許されているかは `db.connections` の `agent.propose` でも分かる。
  - **権限を時間を決めて強める**（#383。`core/server/dbelevate.go`・`core/config/dbperm.go`）：普段は弱い権限で使い、要るときだけ人が時間を決めて強める。
    - **設定**：権限（`[db.permissions.<名前>]`）の `elevate-to`（強めた間に使う権限の名前）と `elevate-max`（一度に強められる時間の上限。`"30m"`・`"1h"`・`"1h30m"`：整数と `h`・`m`・`s` の並び。単位はこの順で、それぞれ 1 回まで。`config.ParseDBDuration`）。2 つは組で、片方だけ・無い権限の名前・自分自身の名前・時間でない値は、その権限の間違いにする（その権限を指す接続は、一覧から外れる）。2 つを書いていない権限は強められない。
    - **状態**：強めた状態（接続の変種ごと・人かエージェントかごとに、元の権限の名前・強めた先の権限（中身も）・強めた時刻・戻る時刻）は、`kisui serve` のメモリだけに持つ（`dbManager.elevations`）。ファイルにも引き継ぎ（`server.handover`）にも渡さないので、`kisui serve` が止まる・引き継がれると元の権限に戻る。時計で消すのではなく、権限を聞かれたときに確かめる：時間が過ぎていれば捨てる。設定が書き換わって、接続の権限が違う名前になっているか、強めた先が名前か中身（`run`・`agent-user` など）の違うものになっていれば捨て（人が見て許したのと違う権限を、強めたことにしない）、`elevate-max` が短くなっていれば、強めた時刻から数えた新しい上限までで終える。
    - **判定**：強めている間、`dbManager.access` は、接続の権限を強めた先に差し替えてから（`config.DBConnection.Elevated`）`Access` に聞く。差し替えるのは権限だけなので、`read-only = true` の接続は強めても `"read"` を超えない。強めた先の `elevate-to` はたどらない（1 段だけ）。エージェントは、強めた先の `agent-user`・`propose` も使う。
    - **頼めるのは Dialog だけ**：`db.elevate`・`db.elevateEnd` は GUI の接続の要求（`session.dbRequest`）にだけある。ペインの中のコマンド（`kisui db`。`core/server/dbcmd.go`）には無いので、コーディングエージェントは自分では強められない。強めた・戻したことは `serve.log` に残す（接続・変種・誰の権限か・元と先の名前・時間）。
    - **時間が過ぎたときに動いている SQL** は、取り消さずに終わるまで待つ。権限は文を始めるとき（`dbWith`）に確かめ、1 つの文は 1 つのログインで動くので、時間が過ぎた後に始める文から元の権限になる。
    - **出し方**：`db.connections` の `human`・`agent` に、強められるなら `elevate: {to, run, maxSeconds}`（`run` は強めた間の実行の段階。`read-only = true` なら `"read"` まで）、今強めていれば `elevated: {from, until, remainingSeconds}`（`from` は元の権限の名前、`until` は戻る時刻、`remainingSeconds` は答えたときの残り。Dialog は、マシンの時計のずれに関わらず `remainingSeconds` で数える）を付ける。強めている間、`permission` と `run` は強めた先のもの。Dialog（`ui/gui/src/features/db/elevateController.ts`）は、DB のタブを出したとき・そのマシンにつながったとき・残りの時間が尽きたときに `db.connections` を聞き直し、DB のタブの見出しに「誰の権限を・何に・残りどれだけ」を出す。`kisui db connections` は `ELEVATED` の列に、エージェントの権限の残りの時間を出す。
  - 権限は事故を防ぐためのもの。`actor` は要求の側が付ける印で、同じ OS のユーザーで動くプログラムは、印を付けずに送ることも、パスワードのファイルを読むこともできる。エージェントに書かせたくない DB では、`agent-user` の DB の権限が守る。
- **ペインの中のコマンド**（`kisui db`。#382。`core/server/dbcmd.go`・`ui/cli/db.go`）：コーディングエージェントが、シェルから DB を使う入口。`kisui pane` と同じく、ペインの秘密を付けた 1 行の `panecmd.Request` を `serve-primary.rpc` に送る（上の「ワークスペース」の「ペインの中のコマンド」。MCP サーバーではない）。接続は、頼んだペインのマシンの `kisui serve` の設定のもの（`--machine` は無い）。
  - **コマンド**：`kisui db connections`（`db-connections`：`db.connections` の結果）・`kisui db schema <接続> [<テーブル>]`（`db-schema`：`db.schema` の結果。テーブルで絞るのはコマンドの側）・`kisui db query <接続> <SQL>`（`db-query`：`db.query` の結果）・`kisui db propose <接続> <SQL>`（`db-propose`）。変種は `--variant`。結果は `panecmd.Reply` の `db` に、上の表の結果の JSON のまま入る（`--json` はそれをそのまま出し、付けなければコマンドが表にする）。`kisui db query` が頼む行数は、既定で 100（`--max-rows` で 10000 まで）：エージェントは受けた行を全部読むので、Dialog（1000）より少なくする。
  - **誰の頼みか**：どれも `actor` が `"agent"`。人として通す道は無い（`panecmd.Request` に `actor` の項目が無い）。Dialog の要求と同じ `dbWith`・同じ権限の判定（`dbManager.access`）を通るので、権限の扱いは上の「権限」と同じ：`db-query` は `run` が `"none"`（権限を書いていない接続も）なら `denied`、`"read"` は DB が書き込みを断る。`db-schema` と `db-connections` は段階に関わらず通す。`db-propose` は `propose` が許すときだけ（権限を書いていない接続では許す）。
  - **パスワードは受け取らない**（引数に書かせない）。下の「パスワード」の 3・4 の場所か、`kisui serve` が覚えているもの（エージェントが接続の `user` でログインするなら、人が Dialog で入力して通ったもの。覚えているのは、その Window がつながっている間だけ）が無ければ、聞かずに `password_required` で断る。
  - **断り方**：`panecmd.Reply` の `error` は `db.*` のエラーの `message`、`code` は、コマンドが見分けるもの：`denied`（権限が許さない）・`password-required`・`not-found`（接続・変種が無い）・`declined`（人が上書きを断った）。コマンドは、エージェントが自分では越えられない断り（`denied`・`password-required`・`not-found`）に、代わりにすることを 1 行足して出す。
  - **長くかかる頼み**：`db-schema`・`db-query` は DB につなぐので、`kisui serve` の読みロック（`opMu`）の外で動かす（下の「ロック」と同じ理由。ペインの秘密を確かめるところまでがロックの中）。コマンドは返事を期限無しで待ち、`kisui serve` は、コマンドが接続を切ったら（止められた）文を取り消す。
  - **入力欄に書く**（`db-propose`）：DB のタブは Window が持つので、`kisui serve` は、SQL（空でない・64 KiB まで）・接続・権限を確かめてから `db.propose` を GUI（owner）に通知し、`db.proposed` を待つ（`kisui pane open` と同じ仕組み。`core/server/update.go` の `askWindowWithin`）。GUI がつながっていなければ断る。GUI（`ui/gui/src/features/db/proposeController.ts`）は、**今のワークスペース**の、頼んだマシン・同じ接続・同じ変種の DB のタブを探す（2 つ以上あれば出しているもの、無ければ並びの最初。1 つも無ければ、ワークスペースの最後に新しく開く）。入力欄が空（空白だけ）か、もう同じ SQL なら、そのまま書く。違う SQL があれば、上書きしてよいかを Dialog で聞く（`DbProposeDialog`：`Enter` と「上書きする」で上書き、`Esc` と「やめる」でやめる。今の SQL とエージェントの SQL を両方出す）。書いたら短い知らせを出す。フォーカスは移さず、出しているタブも変えない（`kisui pane open` と同じ。人は別の作業をしていることがある）。SQL は実行しない。
    - 人の答えを待つので、`kisui serve` は 90 秒待つ（ほかの頼みは 8 秒）。コーディングエージェントがコマンドを待つ時間（2 分のものが多い）より短くして、時間切れを理由と一緒に返せるようにした。待つのをやめたとき（時間切れ・コマンドが止められた）は `db.proposeCancel` を通知し、GUI は問いを閉じて書かない（コマンドが「書けなかった」と返したあとで、上書きされないように）。通知が届かない場合（GUI とそのマシンの接続が切れている）のために、GUI は、マシンとの接続が切れたら、そのマシンの済んでいない頼みを取り下げとして扱う。
    - この Dialog は人の操作と関係なく開くので、開いてから 0.5 秒の `Enter` と、押しっぱなしの `Enter` は受けない（ターミナルに打っていた `Enter` が、読む前に上書きを決めないように）。
    - 頼みが重なったら、GUI は 1 つずつ順に扱う（聞く Dialog は 1 つ。前の頼みが書いた SQL を、次の頼みは上書きとして聞く）。
  - **履歴**：`db-query` が DB に送った文は、人の文と同じ履歴に残し、`actor: "agent"` を付ける（下の「履歴」）。`db-propose` の SQL は残らない（人が実行したときに、人の文として残る）。
- **パスワード**は設定に書かない（`password` のキーは間違いとして返す）。`db.query`（と `db.schema`）のたびに、次の順に探す（`core/db/password.go` の `Passwords`）。
  1. `db.query` の `password`（画面で入力されたもの）。Dialog が `password` を付けるのは `password_required` を受けたときだけなので、2〜4 で見つかって通る接続は何も聞かない。
  2. 前に `password` で渡されて、ログインが通ったもの。`kisui serve` がメモリに覚えている（接続の名前・変種・種類・ホスト・ポート・ユーザーの組ごと）。ファイルにもキーチェーンにも書かず、`kisui serve` の引き継ぎ（`server.handover`）でも渡さない。覚えているのは、入力した Window がつながっている間だけ（下の「入力したパスワードを覚える期間」）。
  3. OS のキーチェーン（macOS だけ。サービス `kisui-terminal-db`、アカウントは接続の名前の汎用パスワード。`/usr/bin/security` で読む）。Linux の Secret Service は使わない（ssh の先のマシンには、聞く相手のセッションバスが無い）。
  4. `~/.pgpass`（PostgreSQL。`PGPASSFILE` があればそちら）・`~/.my.cnf` の `[client]`（MySQL）。
  - どこにも無ければ `password_required`（`data` は `{reason: "missing"}`）。1・2 のパスワードを DB が断ったら、覚えていたものは忘れて `password_required`（`{reason: "rejected"}`）。3・4 で見つけたパスワードを DB が断ったら `password_required`（`{reason: "rejected", passwordSource: "keychain"\|"file"}`。Dialog は聞く画面に見つけた場所を出す。#356）。どれも Dialog はパスワードを聞いて、`password` を付けて送り直す。入力したものが通れば 2 で覚え、次からは 3・4 より先に使う（`~/.my.cnf` の `[client]` に別のサーバーの `password` だけが書いてあっても、その接続を使える）。`password` を省くのと空文字は違う：空文字は「パスワード無しでログインする」。
  - 前の `kisui serve` は、3・4 のパスワードが断られると `db_error`（`{kind: "auth", passwordSource}`）を返していた。Dialog はそれを、ほかの `db_error` と同じく DB の言葉で出す。
  - **入力したパスワードを覚える期間**：2 のパスワードは、入力した Window を閉じるまでのもの。ディスクには、どちらの側も書かない。
    - **`kisui serve` は、持ち主の接続（`session.hello` を済ませた最新の接続）がある間だけ覚える**。持ち主の接続が切れたときと、別の接続が `session.hello` で持ち主に入れ替わったときに、2 のパスワードを全部忘れる（`core/server/db.go` の `forgetDBPasswords`）。入れ替わりでは、新しい持ち主が要求を出せるようになる前に忘れる（前の Dialog で入力したパスワードを、後からつないだ接続に使わせない）。同じ接続からの `session.hello` のやり直しは入れ替わりではないので、忘れない。持ち主でなくなった接続の、返事を待っていた要求が後から通っても、覚え直さない（覚えるのは、渡した接続が持ち主の間だけ。`rememberDBPassword`）。Window がつながっていない間、`kisui db` のコマンドが使えるのは 3・4 のパスワードだけ。3・4 のパスワードと、権限・権限を強めた状態の扱いは変わらない。
    - **Dialog は、入力して通ったパスワードを、閉じるまで自分のメモリに覚える**（`ui/gui/src/features/db/passwords.ts`。localStorage などには書かない）。接続の名前だけでなく、入力したときの行き先（マシン・接続の名前・変種・種類・ホスト・ポート・ユーザー。パスワードを付けて送る前に `db.connections` で確かめる）と一緒に持つ。
    - **つなぎ直したら渡し直す**：Dialog は、`session.hello` が通るたびに、そのマシンに覚えているパスワードを `db.remember` で 1 つずつ送る。ssh が切れてつなぎ直しただけで、人が入力し直さなくても、`kisui db` のコマンドがまた通るようにするため。`kisui serve` の引き継ぎ（`server.handover`）のあとも同じ（新しい `kisui serve` は何も覚えていないので、つなぎ直した Dialog が渡す）。
    - **断られたら、聞かずに 1 度だけ渡し直す**：`password` を付けない要求が、`kisui serve` が入力されたパスワードを持っていないために断られたら（`missing`、または 3・4 のものを使って断られた `passwordSource` 付きの `rejected`）、Dialog は、その接続に覚えているものを `db.remember` で渡し、`password` を付けずに同じ要求を送り直す。1 つの要求につき 1 度だけ。渡せなかった・覚えていなければ、今までどおり聞く。送り直した要求を DB が断ったら（`passwordSource` の無い `rejected`。`kisui serve` は忘れている）、Window も覚えたものを捨てて聞く。要求に `password` を付けて送り直さずに `db.remember` を通すのは、行き先を `kisui serve` に確かめさせるため。
    - **行き先が変わったら使わない**：`db.remember` は、今の設定の接続が、入力したときと同じ種類・ホスト・ポート・ユーザーのときだけ覚える（`core/db` の `SameLogin`。覚えたパスワードを見分ける組と同じ）。設定を書き換えて同じ名前の接続が別のサーバーを指すようになっていたら `remembered: false` で、Window も覚えたものを捨てる。前の行き先のパスワードを、別のサーバーに送らない。
    - **印**：`capabilities` に `db-remember` のある `kisui serve` だけが、上のとおりに忘れ、`db.remember` を受ける。Dialog は、印の無い古い `kisui serve` には `db.remember` を送らず、そのマシンのパスワードを自分では覚えない（古い `kisui serve` は、止まるまで自分で覚えている）。
- **ログインは持ち続けない**：`db.query` の 1 回ごとにログインし、終わったら切る。プールにしないのは、ある SQL がセッションに残したもの（`SET`・`USE`・開いたままのトランザクション・一時テーブル）を、別のタブの次の SQL に渡さないためと、使っていないログインを本番の DB に残さないため。その代わり、トランザクションを要求をまたいで続けることはできない（`BEGIN` だけ送っても、終われば切れて取り消される）。例外は、次の `SET` のあとのログイン。
- **`SET` のあとのログイン**（`core/server/dbtab.go`）：`SET` の変数や設定はログインとともに消えるので、文ごとに切ると `SET` を実行する意味が無くなる。MySQL では、消えた変数が `NULL` になり、次の `SELECT` が間違いも出さずに 0 件になる。そこで、`tab`（DB のタブの id）の付いた `db.query` が `SET`（MySQL の `SELECT … INTO @名前` も。`core/db` の `KeepsState`）を実行したら、そのログインを、同じ `tab` の次の `db.query` のために残し、結果に `loginKept: true` を付ける。
  - **切るとき**：`db.releaseLogin`（タブを閉じた）・30 分使わなかった・持ち主の接続が切れた、または替わった・今の設定と権限で決まるログイン（ユーザー・行き先・読み取り専用か）が、残したものと違う・DB の側で切れていた・データベースを書いていない MySQL の接続で、既定のスキーマを選んだあとに「無し」に戻した（MySQL は、データベースを選んでいない状態に戻せない）。
  - **断り方**：Window は、そのタブの前の結果が `loginKept` なら、次の `db.query` に `loginKept: true` を付ける。そのログインがもう無ければ、`kisui serve` は文を実行せずに `db_error`（`kind` は `login_closed`）を返す。黙って新しいログインで実行すると、変数が `NULL` のまま、違う結果や違う行の更新になるため。Window は印を外し、その次の文は新しいログインで実行する。
  - **トランザクションはまたがない**：文が終わるたびに、開いたままのトランザクションをコミットし、`LOCK TABLES` を外す（`Session.Settle`）。取り消しではなくコミットなのは、`SET autocommit = 0` のあとの文も「文ごとにコミットされる」ままにするため。
  - 木でテーブルを選んだときの `SELECT` には `tab` を付けない（入力欄の `SET` と関わりが無い）。`actor` が `"agent"` の要求では残さない。足した欄なので版は上げない（古い `kisui serve` は `tab` を無視して、文ごとにログインする）。
- **1 つの要求は 1 つの文**。パラメータは無く、`sql` をそのまま送る。`;` で区切った複数の文は DB が断る（PostgreSQL は拡張問い合わせ、MySQL は `multiStatements` を使わない）。`read-only` でなければ、文は 1 つずつ自動で確定する。 PostgreSQL の `COPY` は DB に送る前に断る（`db_error`、`kind` は `query`）：`COPY ... FROM STDIN` は DB がデータを待ち続けて要求が返らなくなり、`COPY ... TO STDOUT` は行が結果として届かない。文の最初の語で見分けるので、サーバーのファイルとの `COPY` も一緒に断る。
- **`read-only`** の接続では、文を読み取り専用のトランザクションで実行して取り消す（PostgreSQL は `BEGIN READ ONLY`。MySQL は `START TRANSACTION READ ONLY` に加えて、セッションを `SET SESSION TRANSACTION READ ONLY` にする：MySQL の `DROP TABLE` などは今のトランザクションを終わらせてから動くので、トランザクションだけでは断れない）。書き込みは DB が断り、`db_error`（`sqlState` は `25006`）で返る。事故を防ぐためのもので、権限の代わりではない（本当に書かせたくなければ、DB の側で読むだけのユーザーを使う）。
- **結果の値**は、DB が書く文字のまま（`psql`・`mysql` が出すもの）で、NULL は `null`。数も文字で送る（`bigint` や `decimal` の桁を、JSON の数で落とさないため）。どう読むかは列の `kind` で分かる：`number`（数。PostgreSQL は `NaN`・`Infinity` もある）、`boolean`（`true` か `false`。PostgreSQL だけ）、`binary`（`0x` と 16 進）、`text`（それ以外。日時・JSON・配列も）。`type` は DB の型の名前（小文字。PostgreSQL は `format_type` の `character varying(20)`・`text[]`、MySQL は `int unsigned`・`varchar`）で、見せるためのもの。
- **結果の上限**：`rows` は `maxRows` 行まで（省くと 1000、最大 10000）、全体で 8 MiB まで。超えた分は入れず、`truncated` が `true`。1 つの値は 1 MiB までで、切ったら `truncatedCells` が `true`。上限に達したとき、`read-only` の接続では DB に文を止めさせる（巨大な `SELECT` を最後まで読まない）。`read-only` でない接続では残りを読み捨てて最後まで実行する（`UPDATE ... RETURNING` を途中で止めると、更新が取り消されるのに、Dialog には最初の行が出てしまう）。
- **ページ送り**（#373。`core/db/wrap.go`）：続きを読むカーソルは持たない（`kisui serve` は、ふつう文ごとにログインし直す）。`offset` が 0 より大きい `db.query` は、`sql` を `SELECT * FROM (\n<sql>\n) AS q LIMIT <maxRows + 1> OFFSET <offset>` と包んで実行し、`offset` 行の後の行を返す（1 行多く読むのは、次のページがあるかを `truncated` で返すため）。包めるのは `SELECT` と `WITH … SELECT`（行を変える部分のある `WITH` は除く）だけで、それ以外に `offset` を付けると、DB に送らずに `db_error`（`kind` は `query`）を返す。見分けは、コメントと引用符（`'…'`・`"…"`・MySQL の `` `…` ``・PostgreSQL の `$tag$…$tag$`）を読み飛ばして最初の語を見るだけで、SQL を解析しない（MySQL の `/*! … */` は中身が実行されるので、読み飛ばさずに文の一部として包む）。結果の **`wrappable`** は、その文を包めるか（列を返す、包める文で、MySQL では列の名前が大文字と小文字を区別せずに重ならない。MySQL は名前の重なる列を持つ派生表を断るため）。**`offset`** は要求の `offset`（`rows` の前にある行数）。Dialog は `wrappable` の結果だけページを送るので、`wrappable` を返さない古い `kisui serve` ではページ送りが出ない（足した欄なので版は上げない）。`offset` 付きの `db.query` は履歴に残らない。
- **並べ替え**（#377。`core/db/wrap.go`）：`orderBy` が 0 より大きい `db.query` は、ページ送りと同じ包み方に `ORDER BY` を付けて実行する（`SELECT * FROM (\n<sql>\n) AS q ORDER BY <orderBy> [DESC] LIMIT <maxRows + 1> OFFSET <offset>`。`desc` が真なら `DESC`）。DB が全部の行を並べるので、`offset` のページもその順の続きになる。列は名前でなく、結果の列の位置（1 から）で渡す：引用符（PostgreSQL は `"`、MySQL は `` ` ``）が要らず、同じ名前の列が 2 つあっても（PostgreSQL では）取り違えない。MySQL は名前の重なる列を持つ派生表を断るので、そういう結果（`wrappable` が偽）は並べ替えられない（Dialog は見出しを押しても何もしない。列に `AS` で別名を付ける）。包めない文に付けると、`offset` と同じく DB に送らずに `db_error`（`kind` は `query`）を返す。位置が列の数を超えれば DB が断る。`orderBy` が負なら `invalid_params`。`orderBy` 付きの `db.query` と、`rerun` が真の `db.query`（並べ替えをやめる・先頭のページに戻るなど、前に実行した SQL を読み直すだけの実行）は、`offset` 付きと同じく履歴に残らない。足した欄なので版は上げない（古い `kisui serve` は `orderBy` を無視して元の順で返す）。
- **既定のスキーマ**（#378）：`schema` の付いた `db.query` は、ログインのあと、文の前に（読み取り専用のトランザクションを始める前に）そのスキーマを設定する。PostgreSQL は `search_path` の先頭に足す（`set_config('search_path', '"<schema>", <ログインの search_path>', false)`。残したログインでは、前の文と同じスキーマなら設定し直さない：間に実行した `SET search_path` を残すため。ログインの `search_path` を後ろに残すのは、`public` の拡張の関数などを見つけ続けるため。無いスキーマを指しても間違いにならず、名前が見つからないだけ）。MySQL は `` USE `<schema>` ``（無い DB なら、DB の間違いが `db_error`（`kind` は `query`）で返る）。名前は引用符で囲むので、どんな字でも 1 つのスキーマとして扱う。ログインはふつう文ごとなので（「ログインは持ち続けない」）、Dialog はタブで選んだスキーマを実行のたびに付けて送り、ページ送りと並べ替えの実行には、最初に実行したときのスキーマを付ける。省くか `""` なら何も設定しない（DB の既定のまま）。足した欄なので版は上げないが、古い `kisui serve` は `schema` を黙って無視して DB の既定のスキーマで実行する（書き込む文も）ので、`schema` を読む `kisui serve` は `capabilities` に `db-schema` を入れ、Dialog はこの印の無い `kisui serve` のタブでは既定のスキーマを選ばせない（選ぼうとしたら理由を出す）。`db.schema`（一覧）には付けない（スキーマ・テーブルは名前付きで返るので）。
- **`rowsAffected`** は文が変えた行数（`INSERT`・`UPDATE`・`DELETE` と、行を返さない文）。読むだけの文では無い。**`elapsedMs`** は、文を送ってから最後の行を読むまでのミリ秒（小数あり）で、ログインの時間は入らない。
- **取り消し**：`db.cancel` か、GUI の接続が切れたとき（`kisui serve` の引き継ぎで古い `kisui serve` が終わるときも）。接続を切るだけでなく、DB に文を止めさせる（PostgreSQL は取り消しの要求、MySQL は別のログインからの `KILL QUERY`）：切るだけだと、長い `UPDATE` を DB が最後まで実行することがある。5 秒たっても止まらなければ接続を切る。
- **`db_error`** の `message` は DB の言葉そのまま（訳さない）。`data` は `{kind, sqlState?}`。`kind` は `connect`（つながらない）・`auth`（パスワードが断られた。今の `kisui serve` は返さず、`password_required` にする）・`query`（DB が SQL を断った）・`cancelled`・`login_closed`（残したログインがもう無いので、文を実行しなかった）。ほかに、権限が実行を許していなければ `denied`（上の「権限」）、`connection` が設定に無ければ `not_found`、`actor` が知らない値・`sql` が空・`maxRows` が負・`queryId` が動いている別の文と同じなら `invalid_params`、同時に動く `db.query` が 8 を超えたら `busy`。
- **スキーマの一覧**（`db.schema`。`core/db/catalog.go` の `ReadCatalog`）：1 回のログインで、カタログを読む SQL と既定のスキーマを読む SQL の 2 つを順に実行する。PostgreSQL はログインした DB のスキーマ（`pg_catalog` を読む。型は `db.query` と同じ `format_type`）、MySQL はスキーマ＝DB で、ユーザーに見える全部の DB（`information_schema` を読む。型は `COLUMN_TYPE` の `varchar(20)`・`int unsigned`）。型は DB が返した文字のまま変えない（MySQL の `enum('Active')` の値や、PostgreSQL の引用符付きの `"Mood"` の大文字を保つ）。システムのスキーマ（PostgreSQL の `information_schema`・`pg_` で始まるもの、MySQL の `information_schema`・`mysql`・`performance_schema`・`sys`）は入れない。テーブルの無いスキーマも入る。`kind` は `table`（PostgreSQL の分割したテーブル・外部テーブルも）か `view`（PostgreSQL のマテリアライズドビューも）。並びはスキーマ・テーブルは名前の順、列はテーブルの中の順。列は全体で 100000 個（と 8 MiB）までで、超えたら `truncated` が `true`（その先のスキーマ・テーブルが無く、最後のテーブルの列が欠けることがある）。インデックス・外部キー・トリガーは返さない。`defaultSchema` は、スキーマ名の無い文が使うスキーマの名前で、一覧とは別の 1 文（PostgreSQL は `current_schema()`、MySQL は `DATABASE()`）を同じログインで読む。無いとき（MySQL で DB を指定せずに接続した、PostgreSQL の `search_path` にあるスキーマが 1 つも無い）は、フィールドを省かず `null`。システムのスキーマなど、`schemas` に入っていない名前のこともある。足した欄なので版も `capabilities` の印も足さない：古い `kisui serve` は欄を返さないので、Dialog は欄が無い（`undefined`）ことで古いと分かる。
  - **1 回で全部返す**のは、`db.*` が要求のたびにログインするため（スキーマごとに聞くと、そのたびにログインする）と、木を開いた後で開け閉めしても待たないため。スキーマが非常に多い DB で足りなくなれば、`schema` で絞る引数を足せる。
- **テーブルの構造**（`db.structure`。`core/db/structure.go` の `ReadStructure`。#379）：1 回のログインで、列・インデックス・外部キーを読む SQL を 3 つ順に実行する（PostgreSQL は `pg_catalog`、MySQL は `information_schema`）。`columns` はテーブルの中の順で、`type` は `db.schema` と同じ書き方、`nullable` は NULL を入れられるか、`default` は既定値を DB が書いたまま（PostgreSQL は式（`nextval('t_id_seq'::regclass)`・`'x'::character varying`）、MySQL は `COLUMN_DEFAULT` で文字列は引用符無し）、無ければ `null`。`indexes` は主キーが先、ほかは名前の順。`columns` はキーの並びで、PostgreSQL の式のキーは式の文字、MySQL の式のキーは `""`。`primary`・`unique`、`method` は作り方（小文字。`btree`・`hash`・`gin`・`fulltext` など）。MySQL の主キーの名前は `PRIMARY`。`foreignKeys` は、このテーブルからほかのテーブルを指すもの（指されるものは入らない）で、名前の順。`columns` と `refColumns` は同じ順で対になる。`onUpdate`・`onDelete` は `NO ACTION`・`RESTRICT`・`CASCADE`・`SET NULL`・`SET DEFAULT`。名前は SQL の文字として埋め込まず、UTF-8 の 16 進から DB の中で戻した値と比べる（PostgreSQL は `convert_from(decode('…', 'hex'), 'UTF8')`、MySQL は `_utf8mb4 X'…'`）ので、引用符・バックスラッシュ・DB のバックスラッシュの設定によらず、どんな名前でも 1 つのテーブルとして扱う。MySQL は大文字と小文字の違う名前を取り違えないよう、バイトとしても比べる。一覧はそれぞれ 100000 行までで、超えたら `truncated` が `true`。Dialog は、木でテーブルを選んだタブの結果の場所の上に「データ」と「Structure」の切り替えを出し、「Structure」を初めて出すときに頼む（DB のタブの Dialog（リーダーの `a`）の `r` で頼み直す）。`db-structure` の無い `kisui serve` のタブでは、頼まずに理由を出す。
- **履歴**（`db.history`。`core/db/history.go` の `History`）：`db.query` が、ログインが通って SQL を DB に送るたびに、その接続の履歴に足す（`sql`：送った SQL そのまま、`at`：送った時刻（UTC、ミリ秒まで。RFC 3339）、`ok`：DB が間違いなく実行したか。取り消したものは `false`、`actor`：コーディングエージェントの文（`kisui db query`）なら `"agent"`。人の文には無い。履歴の Dialog は、エージェントの文に札を付ける）。結果の行は残さない。ログインできなかった SQL（`password_required` など）は実行していないので残さない（送り直すと同じ SQL が 2 つ残るのも避ける）。`db.schema` も残さない。
  - **接続ごと・変種ごと**：接続の `name`（変種があれば `name` と変種の名前の組。`db.HistoryKey`）ごとに別のファイルで、ほかの接続・ほかの変種の SQL は出ない（本番と開発の SQL が混ざらないように）。変種の無い接続のファイルは、変種ができる前と同じ名前。接続を名前で見分けるので、名前を変えると履歴は引き継がれず、同じ名前で別の DB を指すように書き換えると履歴はそのまま続く。
  - **置き場**：`kisui serve` が動くマシンの、`serve.log` と同じフォルダの `db-history/`（`$XDG_STATE_HOME/shijimi-editor<suffix>/db-history/`）。ファイルは接続の名前の SHA-256（16 進）に `.jsonl`（名前にどんな文字があってもよく、大文字と小文字を区別しないファイルシステムでも `Prod` と `prod` が混ざらないように）。中身は 1 行に 1 つの `{sql, at, ok}` の JSON で、古い順。足すたびに一時ファイルに全部書いてから置き換える（書きかけを残さない）。フォルダは 0700、ファイルは 0600（SQL にパスワードなどが入ることがある）。壊れた行は読み飛ばす。
  - **上限**：接続ごとに新しいものから 1000 件、ファイルで 4 MiB まで。64 KiB を超える SQL は残さない（貼り付けたダンプなどで、ほかの履歴を押し出さないためと、切った SQL を実行し直させないため）。
  - 履歴に書けなくても `db.query` の結果は返し、`serve.log` に書けなかったことだけを書く。
- **ロック**：`db.*` は、ほかの要求と違って `kisui serve` の読みロック（`opMu`）の外で動く。SQL は長くかかることがあり、ロックを持つと、その間 `server.handover`（書きロックを待つ）と、それを待つ全部の要求が止まる。`db.*` はワークスペースやターミナルの状態に触らないので、ロックは要らない。
- **TLS**：接続の `tls`（`core/config/db.go`）に従う。`"prefer"`（既定）は DB が TLS を出せば使い、証明書は確かめない（PostgreSQL の `sslmode=prefer`、MySQL の `tls=preferred`。どちらも標準のクライアントの既定）。`"disable"` は使わない（`sslmode=disable`・`tls=false`）。`"require"` は必ず使い、証明書は確かめない（`sslmode=require`・`tls=skip-verify`）。`"verify"` は必ず使い、証明書と、証明書のホスト名が `host` と合うかを確かめる（`sslmode=verify-full`・`tls.Config{ServerName: host}`）。確かめる認証局は `tls-ca`（PEM のファイル。絶対パスか `~` で始まるパス）で、無ければ OS の認証局（PostgreSQL は `sslrootcert=system`）。PostgreSQL では `sslrootcert` を必ず書き（確かめないときは空）、`PGSSLROOTCERT` や `~/.postgresql/root.crt` が `require` を認証局の確認に変えたり、`verify` の認証局を差し替えたりしないようにする。`tls-ca` のファイルはログインのたびに読む。Unix ソケット（`host` が `/` で始まる）では TLS を使わないので、設定で `"require"`・`"verify"` を間違いにする（書いても使われないのに、守られているように見えるため）。`tls-ca` も `"verify"` でなければ間違い（変種が受け継いだものも）。クライアントの証明書は設定に無い。
- **ログ**：`serve.log` には、失敗した接続の名前だけを書く。SQL とパスワードは書かない。

### プロキシ（HTTP・HTTPS の通信の記録。#409）

Dialog が選んだタブの HTTP・HTTPS の通信を、`kisui serve` が動かすプロキシ（Go の `proxy` パッケージ）に通して記録し、Dialog のパネルに一覧と中身を出す。`session.hello` の `capabilities` に `"proxy"` がある `kisui serve` だけが受ける。作りと、決めたことの理由は `docs/design/browser-and-proxy.md` の「通信を記録するプロキシ（#409）」。

- **通す単位（scope）**：単位ごとに、待ち受け口（そのマシンの `127.0.0.1` の空いているポート）と記録を 1 つずつ持つ。同時に 64 まで。
  - ターミナルのタブ（このサーバーのワークスペース）：`proxy.start` に `workspaceId` を渡す。scope は `"ws:<ワークスペースの id>"`。通している間に開いたペイン（`term.create`・`kisui pane split`・残したペインの `term.restart`）に、プロキシと認証局の環境変数を渡す。先に開いていたペインには渡らない。
  - 内蔵ブラウザのタブ：`proxy.start` に `scope`（Dialog が決めた名前。Dialog は `"browser:<タブの id>"` を使う）を渡す。Dialog が、返ったポートをプロキシにした webview を作る（手元のマシンの `kisui serve` に頼む）。
- **記録**：単位ごとに 1000 件まで。本文は 1 つにつき先頭の 256 KiB まで（超えた分は捨てて `truncated`。通信そのものは切らない）、単位の本文の合計は 64 MiB まで。超えたら古い通信から捨てる。メモリーにだけ持ち、`kisui serve` を止める・引き継ぐと消える。
- **引き継ぎ（`server.handover`）**：待ち受け口は fd ごと次の serve に渡す（環境変数にポートを持つペインが、引き継いだあとも通信できる）。記録と、通している最中の接続は渡さない。要求を止めるのを入れていたこと（`proxy.hold`）も渡さない（止めていた要求は接続ごと切れ、次の serve は止めない所から始まる）。

| メソッド | 向き | パラメータ → 結果 |
| --- | --- | --- |
| `proxy.start` | → shj | `{scope?, workspaceId?}`（どちらか 1 つ）→ `{scope, workspaceId?, port, recording, caCert, flows: [Flow]}`。通し始める。`caCert` は認証局の証明書（PEM）で、Dialog は内蔵ブラウザのタブにこれに連なる証明書だけを受け入れさせる（これより前の `kisui serve` は返さず、macOS の Dialog はタブを通さない）。もう通していれば、同じ待ち受け口のまま答える（やめていたワークスペースは、記録を始め直す）。`flows` はそれまでの記録（古い順）。ワークスペースが無ければ `not_found`、`scope` も `workspaceId` も無い・`scope` の形が違う（英数字と `_` `.` `:` `-` で 64 字まで。`ws:` では始めない）なら `invalid_params`、通している数が上限なら `busy`、認証局・待ち受けを作れなければ `internal_error` |
| `proxy.stop` | → shj | `{scope}` → `{}`。内蔵ブラウザのタブの scope は、待ち受け口を閉じて記録を捨てる。ワークスペースの scope は、新しいペインに環境変数を渡すのをやめ、待ち受け口は中身を見ず・記録もせずに中継だけを続ける（環境変数を持ったままのペインのプログラムが通信できるように。閉じるのは `workspace.close`）。scope が無ければ `not_found` |
| `proxy.list` | → shj | `{}` → `{scopes: [{scope, workspaceId?, port, recording, holding, caCert}]}`。`recording` が false なのは、やめたあと中継だけしているワークスペース。`holding` は、要求を止めるのを入れているか（`proxy.hold`。#411 より前の `kisui serve` は返さない）。Dialog は、つないだときにこれで合わせる（ターミナルのタブは通したまま戻る。使っていない内蔵ブラウザのタブの scope は止める） |
| `proxy.flows` | → shj | `{scope}` → `{flows: [Flow]}`（古い順）。scope が無ければ `not_found` |
| `proxy.detail` | → shj | `{scope, id}` → `Flow` に `{protocol, connectTo?, reqBodyUnread?, reqHeaders: [[名前, 値]], respHeaders, reqBody: Body, respBody: Body}` を足したもの。`reqBodyUnread` は、止めている（`state` が `held`）要求の本文を読んでいない（大きさが分からない・256 KiB より大きい。`reqBody` は空で、流すと本文はそのまま行き先に送られる）。ヘッダーは名前の順。`connectTo` は、`Host` と違う所につないだ通信（`CONNECT` で頼まれた行き先が中の要求の `Host` と違う。`curl --connect-to` など）の、つないだ先（`host:port`）。その通信をもう覚えていなければ `not_found` |
| `proxy.resend` | → shj | `{scope, from, method, url, headers: [[名前, 値]], body?, connectTo?}` → `{flow: Flow}`（#410。`capabilities` に `"proxy.resend"` がある `kisui serve` だけが受ける）。記録した通信 `from` の要求を書き換えて、プロキシから送り直す。送った通信は、同じ scope の記録に新しい通信（`resentFrom` が `from`）として足し、送り始めたところで答える（応答は `proxy.flow` で知らせる）。応答はページ・シェルには返さない。`url` は `http://` か `https://` の絶対 URL（`#` 以降は送らない）。`headers` は送るヘッダーで、同じ名前を何度書いてもよい。`Host` は、`url` のホストの代わりに `Host` として送る（つなぐ先は `url` のホスト）。`connectTo`（`host:port`）を渡すと、`url` のホストではなく、そこにつなぐ（証明書は `url` のホストの名前で確かめる。`proxy.detail` の `connectTo` の通信を同じ所に送り直すため）。`Content-Length`・`Transfer-Encoding` は本文から決めるので見ない。`User-Agent` を書かなければ付けない。`body` は字の本文（UTF-8 で送る）。省くと、元の通信の本文を覚えたまま送る（字でない本文・圧縮した本文もそのまま）。記録している間と同じく、`Accept-Encoding` は `gzip` か `identity` に書き換えて送る（記録に残すのは書いたままのヘッダー）。行き先へは、クライアントの通信と同じく直接つなぐ。断られ方：scope・通信が無ければ `not_found`、メソッド・URL・ヘッダーの形が違う・`connectTo` が `host:port` でない・この待ち受け口自身を指す・`body` を省いたが元の本文が記録の上限で切れているなら `invalid_params`、同時に送り直している（応答を受けている）通信が、もう 16 あれば `busy`。待ち受け口を閉じると、受けている途中の応答も切る |
| `proxy.hold` | → shj | `{scope, on}` → `{holding}`（#411。`capabilities` に `"proxy.hold"` がある `kisui serve` だけが受ける。`proxy.release` も同じ）。scope の要求を、行き先に送る前に止めるかを切り替える。既定は止めない。入れている間、クライアント（ページ・ペインのプログラム）の要求は、`state` が `held` の通信として記録に足し（`proxy.flow` で知らせる）、`proxy.release` を待つ。止めるのは要求だけ（応答と、`proxy.resend` の要求は止めない）。本文は、大きさが分かっていて（`Content-Length`）256 KiB までなら、止める前に読んで記録に入れる（中身を見て書き換えられる）。大きさが分からない・それより大きい本文は読まずに止める（`proxy.detail` の `reqBodyUnread`）。同時に止めるのは 1 つの scope で 100 まで（超えた要求は、空くまで記録に出ずに待つ。止めずに流しはしない）。止めている通信は、記録の上限を超えても捨てない。`on` を false にすると、止めていた要求はそのまま流れる。ワークスペースの scope の `proxy.stop`・Window の接続が切れたとき（今の GUI がいなくなったとき）も、同じように流れて、止めるのをやめる（決める相手がいないまま待たせ続けない）。待ち受け口を閉じるとき（内蔵ブラウザのタブの scope の `proxy.stop`・`workspace.close`・`kisui serve` の終了と引き継ぎ）は、流さずに、応答を返さないまま接続ごと切る（`state` は `failed`、`error` に閉じたこと）。止めている間に、クライアントが待つのをやめたら（切った・時間切れ）、その通信は `failed` になる（HTTP/1.1 の、本文を読まずに止めた要求は、切られても気づけず、`held` のまま残る。`proxy.release` か `on: false` で片付く）。プロキシの側には、止めている時間の上限は無い。scope が無い・やめたあと中継だけしているなら `not_found` |
| `proxy.release` | → shj | `{scope, id, action, method?, url?, headers?, body?, connectTo?}` → `{}`（#411）。止めている要求 `id` を、`action` のとおりにする。`"forward"`：そのまま流す。`"edit"`：書き換えて流す。`method`・`url`・`headers`・`body?`・`connectTo?` は `proxy.resend` と同じ形・同じ確かめ方（`body` を省くと、元の本文をそのまま送る。読んでいない本文もそのまま流れる）。書き換えた要求は、元の要求の代わりに行き先へ行き、応答はクライアントに返る。記録は同じ `id` のまま、書き換えたあとの要求になり、`edited` が付く。`"drop"`：行き先に送らず、クライアントに 502 を返す（`state` は `failed`、`error` に捨てたこと）。断られ方：scope が無い・その通信を止めていない（もう流した・捨てた・クライアントが待つのをやめた）なら `not_found`、`action` が違う・書き換えた要求の形が違う（要求は止めたまま）なら `invalid_params` |
| `proxy.flow` | ← GUI | `{scope, flow: Flow}`。通信が始まった・変わった（止めた・流した・要求の本文を送り終えた・応答のヘッダーが来た・終わった）。同じ `id` の行を置き換える |

- `Flow`：`{id, time, method, scheme, host, path, status, state, error?, reqSize, respSize, durationMs, mime?, resentFrom?, edited?}`。`id` は scope の中の通し番号（1 から）、`time` は始まった時刻（Unix のミリ秒）、`path` はパスとクエリ、`status` は応答のステータス（まだ・無いときは 0）、`state` は `held`（行き先に送る前に止めている。`proxy.hold`）・`pending`（応答を待っている・本文を受けている）・`done`・`failed`（行き先につながらない・行き先の証明書が正しくない・途中で切れた・止めたあと捨てた・止めている間にクライアントが待つのをやめた・止めている間に待ち受け口を閉じた。理由は `error`）、`reqSize`・`respSize` は本文の通ったままの大きさ（圧縮されていれば圧縮後）、`mime` は応答の `Content-Type` の種類。`resentFrom` は、`proxy.resend` で送り直した通信のとき、元の通信の `id`。`edited` は、止めて書き換えてから流した通信（`proxy.release` の `edit`）。
- `Body`：`{size, truncated?, text?, binary?, encoding?}`。UTF-8 の字として読めれば `text`、読めなければ `binary: true`。`gzip`・`deflate` は展開してから見る（展開は 1 MiB まで）。展開できない圧縮（`br`・`zstd`）は `binary: true` と `encoding`。ただし、記録している間は、行き先に `gzip` だけを頼む（クライアントの `Accept-Encoding` に `gzip` があれば `gzip`、無ければ `identity` に書き換えて送る）ので、ふつうは展開できる。応答はクライアントに書き換えずに返す。記録に残す要求のヘッダーは、クライアントが送ったままのもの。
- **プロキシの動き**：HTTP のプロキシとして待ち受ける。`CONNECT` は、最初のバイトが TLS なら、認証局で行き先の名前の証明書を作って間に入る（HTTP/2 も話す）。HTTP の要求がそのまま書かれていれば（macOS の WebView は `http://` も `CONNECT` で送る）、それも記録する。どちらでもなければ、中身を見ずに中継する。行き先へは直接つなぎ（`kisui serve` のプロセスの `HTTPS_PROXY` などは見ない）、行き先の証明書は OS の認証局で確かめる（正しくなければ 502 を返し、`state` は `failed`）。WebSocket などへの切り替え（101）は、切り替えたあとの中身を記録しない。
- **認証局**：マシンごとに 1 つ。初めて `proxy.start` を受けたときに作り、`kisui serve` の状態のフォルダに置く：`proxy-ca-key.pem`（秘密鍵と証明書。0600。ほかの人に読める権限なら使わない）・`proxy-ca.pem`（証明書だけ）・`proxy-ca-bundle.pem`（OS の認証局の束に足したもの。束を丸ごと置き換える変数に渡す）。OS には入れない。`kisui proxy` も同じものを使う。
- **ペインに渡す環境変数**：`HTTPS_PROXY`・`HTTP_PROXY`・`https_proxy`・`http_proxy`（`http://127.0.0.1:<ポート>`）、`SSL_CERT_FILE`・`NIX_SSL_CERT_FILE`・`CURL_CA_BUNDLE`・`REQUESTS_CA_BUNDLE`・`GIT_SSL_CAINFO`・`AWS_CA_BUNDLE`・`CARGO_HTTP_CAINFO`（束）、`NODE_EXTRA_CA_CERTS`・`DENO_CERT`（証明書だけ）。`term.create` の `env` に同じ名前があれば、そちらが勝つ。

### マイク（`kisui arecord`。#717）

ssh 先（マイクの無いマシン）のターミナルの中のプログラムが、Window の動くコンピュータのマイクで録音できるようにする。Claude Code の `/voice` が、Linux では PATH の `arecord`（alsa-utils）の標準出力から音を読むのを使う。

- serve は、ターミナルのシェルの PATH に `arecord`（`core/server/shellinit/bin/arecord`。`pbcopy`・`pbpaste` と同じフォルダ）を置く。中身は `kisui arecord`。そのコンピュータに音のデバイスがあり（`/proc/asound/cards`）、本物の `arecord` も PATH にあれば、本物に任せる。
- `kisui arecord` は、Claude Code の呼び方だけに応える：`--version`（版の行を出して終了コード 0）、`-f S16_LE -r 16000 -c 1 -t raw /dev/null`（試し：マイクを頼める Window がつながっていれば 0、いなければ理由を標準エラーに書いて 1。何も録らない）、`-f S16_LE -r 16000 -c 1 -t raw -q -`（録音：16kHz・16 bit・モノラルの raw を標準出力に書き続け、SIGTERM か `-d` の秒数で止まる）。ほかの形式は断る。
- `kisui arecord` は serve-primary.rpc に panecmd の `{cmd: "mic", probe?, program}` を送る（`program` は、`kisui arecord` を起動したプログラムの名前。Linux の `/proc/<親>/comm`。Window が聞くときに出す。ターミナルの中のプログラムが決める値なので、信じてよい名前ではない）。probe でなければ、serve は Window に `mic.start {id, pane, workspaceId, program}`（`workspaceId` はそのターミナルの Terminal tab）を通知し、Window の `mic.started {id, error?}` を待つ（ユーザーが Dialog に答えるのを待つので 2 分）。`error` があれば、その理由（code `declined`）を返事にする。無ければ OK の返事の 1 行を書き、そのあとは Window の `mic.data {id, data}`（16kHz・16 bit・モノラルの raw を base64 にしたもの）の中身を、同じ接続にそのまま書き続ける。
- 終わり方：`kisui arecord` が止まって接続が切れたら、serve は Window に `mic.stop {id}` を通知する（Window はマイクを閉じる）。Window が `mic.stopped {id}` を送ったとき（マイクが使えなくなった）と、音が 5 秒届かないとき（Window が切れた）は、serve が接続を閉じる。
- Window は session.hello の `capabilities` に `mic` を入れる。入れていない Window（古い版）には頼まず、`kisui arecord` は「古い」と断る（試しも 1 で終わる）。
- 許すか：Window は Machine ごとに、ユーザーに聞く（`Use the microphone?` の Dialog。`Do not allow`・`Allow once`・`Always allow on <Machine>`）。`Always allow` は Machine ごとに覚え、Machine Dialog で取り消せる。録っている間、そのターミナルのタブに `MIC` の印を出す。

### ssh 越しに kisui を起動する

GUI はシステムの `ssh` を子プロセスとして起動する（`~/.ssh/config` と ssh-agent をそのまま使うため）。ssh がパスワードや 2 段階認証を求めるときは `SSH_ASKPASS` で GUI の Dialog に出す。質問の文はつなぎ先のサーバーが決められるので、Dialog は、どのマシンへの接続の質問か（サイドバーに出る名前と、名前を付けていれば ssh の行き先。マシンの色の丸を添える）を見出しの段に出し、質問の文は「ssh が出した文」と断った枠の中に出す。行き先は、GUI が ssh を起こすときに環境変数 `SHIJIMI_ASKPASS_TARGET` で askpass に渡した値で、行き先の無い質問は Dialog に出さずに断る（`askpass.rs`）。

1. **kisui の場所**：`~/.cache/kisui-terminal/<GUI の版>/kisui` だけ。リモートの PATH の `kisui` は使わない（GUI と同じ版しか使わないため。`SHIJIMI_REMOTE_KISUI` で場所を手で指定したときを除く）。無ければ、ユーザーに聞いてから GUI が転送する。PATH の `kisui` には触らない。リモートの OS とアーキテクチャは `uname -sm` で調べ、合う実行ファイルを GitHub Releases から GUI が取って送る。取ったら送る前に、GitHub Releases の checksums（GUI の Release に上げる `SHA256SUMS`。`sha256sum` の形式）にある SHA-256 と、取得した実行ファイルを比べる（取得の段階の確認。合わなければ ssh を起動する前に捨てる）。リモートに置いたファイルも同じ値かを確かめる（転送の壊れの確認。リモートで一時ファイルの SHA-256 を計り、合ったときだけ `kisui` の名前にする）。kisui が無いことは、2 のコマンドの終了コード 97 で知る（`ssh` 自身の失敗は 255）。取り先は shj のリリースではなく GUI の Release（#581）で、普通の版はタグ `kisui-terminal-v<GUI の版>` の `kisui-<os>-<cpu>`、nightly 版の GUI は動くタグ `kisui-terminal-nightly` の `kisui-nightly-<os>-<cpu>` を取る。
2. **つなぐ**：`ssh -T host -- sh -c '<1 の場所に kisui があれば exec <kisui> attach、無ければ exit 97>'`（ログインシェルが fish などでも動くよう `sh -c` で包む。環境変数 `SHIJIMI_REMOTE_KISUI` で場所を指定したときは、その場所だけを見て `command -v <kisui> >/dev/null 2>&1 || exit 97; <kisui> attach`）（`-T` は端末を割り当てない）。ユーザーの `ssh_config`（`ControlMaster` など）はそのまま効く。
3. **`kisui attach` がすること**（リモートで動く橋渡し）：
   1. 標準出力に `@@shj-rpc 1@@` を出し、すぐあとに `attach.info`（自分の実行ファイル `os.Executable`・版・`KISUI_SHJ_DIR`）を 1 行出す。
   2. ソケットのフォルダを見て、`kisui serve` が動いていれば、その Unix ソケットにつなぐ。**すでに動いている shj につなぎ直す方法はこれ。** ssh のたびに新しい shj は起動しない。
   3. 動いていなければ、`kisui serve` を切り離して起動する（`setsid`。標準入出力は閉じ、ログはファイルへ）。ソケットができるまで（最大 5 秒）待ってつなぐ。2 台の GUI が同時に起動しても 1 つになるよう、ソケットのフォルダの中のロックファイル（`flock`）を使う。
   4. 標準入出力とソケットの間を、バイトのままコピーする（プロトコルは解釈しない）。どちらかが閉じたら終わる。
4. **「ローカル」**：`ssh` を挟まず、GUI が、自分と一緒に配った `kisui`（AppImage の `usr/bin/kisui`、.app の `Contents/MacOS/kisui`、Nix のパッケージの `../libexec/kisui`。環境変数 `SHIJIMI_KISUI` があればそれを使う）の `kisui attach` を直接起動する。PATH の `kisui` や `shj` は探さない（GUI と同じ版しか使わない）。Finder や Dock から起動した macOS のアプリはログインシェルの PATH を引き継がないので、起動のときにログインシェル（`$SHELL -l -i -c`、5 秒で諦める）に PATH を聞き、GUI の PATH とよく使う場所（`~/.nix-profile/bin`・`/opt/homebrew/bin`・`/usr/local/bin`・`~/.local/bin` など）を足して、`kisui attach` に渡す（`kisui serve` の中のターミナルが `shj` などを見つけるため）。待つのはメインスレッドの外（`connect` は async のコマンド）。`kisui attach` にもこの PATH を渡す（`kisui serve` の中のターミナルが引き継ぐ）。
4b. **ペインの中の `shj`**：kisui は、ペインのターミナル（`term.create`・`term.restart` を含む）を始めるとき、同梱の shj のあるフォルダを `PATH` の先頭に足す。フォルダは、環境変数 `KISUI_SHJ_DIR`（Nix のパッケージで GUI が渡す。`../libexec/shj-bin`）、無ければ kisui の実行ファイルと同じフォルダ（AppImage の `usr/bin`、.app の `Contents/MacOS`、リモートのキャッシュ `~/.cache/kisui-terminal/<GUI の版>/`）の `shj`。リモートでは、1 の転送で kisui の前に同じ Release の `shj-<os>-<cpu>`（nightly は `shj-nightly-<os>-<cpu>`）も同じ確かめ方で入れる。Nix の GUI は shj を `bin/` に出さない。
   - **版によらないフォルダ**（#166）：PATH に足すのは、上のフォルダそのものではなく `<キャッシュ>/kisui-terminal/current<チャンネル>/`（Linux は `~/.cache/kisui-terminal/current/`、macOS は `~/Library/Caches/kisui-terminal/current/`。nightly は `current-nightly`）。中の `shj` と `kisui` は、上の `shj` と serve 自身の実行ファイルへのシンボリックリンクで、serve が始まるとき（引き継いだときも）とターミナルを始めるたびに向け直す。シェルの `KISUI_EXE`（`pbcopy`・`pbpaste` が呼ぶ kisui）と `KISUI_SHJ_PATH_DIR` もこのフォルダを指す。版を上げて serve が引き継いでも、前から開いているシェルの環境変数は変わらないので、版ごとのフォルダを渡すと古い版を起動し続ける（古い版のフォルダが消されると動かなくなる）。そのための仕組み。向け直しは一時的な名前でリンクを作ってから rename する（途中で起動しても、前か今の版のどちらかの完全なリンクが見える）。フォルダは 0700 で作り、キャッシュのフォルダ・`kisui-terminal`・`current` のどれかをほかのユーザーが書き換えられる（持ち主が本人でない、グループかほかの人が書ける、`kisui-terminal` か `current` がシンボリックリンク）ときは使わず、版ごとのフォルダを渡す。ただし `kisui-terminal` と `current` が本人のフォルダ（シンボリックリンクでない）なら、グループとほかの人の書き込みは落としてから確かめる（umask 002 のホストでは、グループに書ける許可で作られるため。GUI もリモートに入れるとき `chmod go-w` する）。同梱の shj が無ければ `shj` のリンクを消す。実行ファイルの名前が `kisui` でないとき（`go test`・`go run`）は触らない。
5. **版が違う `kisui serve` が動いていたら**：`attach` は版が違っても動いているサーバーにつなぐ（`attach` は入れ替えない）。GUI が `session.hello` の結果と `attach.info` を比べて気づき、ユーザーに聞かずに、`server.handover` に `kisui attach` 自身の実行ファイル（ローカルならアプリに同梱した kisui、リモートなら 1 の場所。`attach.info` の `executable`）を渡して入れ替えさせる（前の節の「版が違うとき」、「`kisui serve` の引き継ぎ」の節）。リモートに GUI の版の kisui が無ければ、今までどおり 1 で入れるかを聞いてから入れ、入れた kisui の `attach` が名乗ったところで入れ替える。

セキュリティ：Unix ソケットは 0700 のフォルダの中（自分のユーザーだけ）。そのフォルダは、使う前に持ち主と権限を確かめる（上の「ソケットの置き場所」）。`kisui serve` はネットワークに待ち受けない。リモートの認証は ssh に任せる。`kisui attach` の段階で追加の認証はしない（同じユーザーなら元々シェルを開ける）。

### サーバーモード（`kisui serve`）の中身

- `kisui serve` は `core` を持たない（P14 の `core.Workspaces` は #557 で外した）。持つのは、ワークスペース・ターミナル・ファイルツリー（`tree.*`・`git.*`）・ペインの `shj` との連携（`serve-primary.rpc`）だけ。
- 制御用ソケット（`ctl`）と Claude Code 連携（`ide`）は持たない。`shj diff`・`shj exec` は、ペインの `shj` のソケットへ届く（「ペインの shj」の節）。言語サーバーと整形も `kisui serve` では起動しない（direnv の環境を読む処理は、編集が `kisui serve` の外に出たので要らなくなり、外した）。
- `core.Port` は `kisui serve` が満たさない。クリップボードへの書き込み（OSC 52）と URL を開く操作は、ペインの `shj` の端末が GUI の coneko-term に送る。
- ログは `$XDG_STATE_HOME/shijimi-editor/serve.log`（無ければ `~/.local/state/…`）。サイズが 10 MiB を超えたら先頭を捨てる。

### `kisui serve` の引き継ぎ（`server.handover`）

`kisui serve` は GUI から切り離して動くので、GUI を更新しても前の版の serve が動き続ける。`server.handover` で、動いている serve（古い serve）が、ペインのシェルと画面を消さずに別の実行ファイルの serve（新しい serve）に入れ替わる。protocol 4.1 で足した（`capabilities` に `server.handover`）。これより前の serve は引き継げないので、ユーザーが 1 回だけ手で終わらせる。実装は `core/server/handover.go`（古い serve）と `core/server/adopt.go`（新しい serve）。

1. **起動**：古い serve は、頼まれた実行ファイルを `kisui serve --handover` で起動する（自分で実行ファイルを探さない）。環境変数は「環境変数」の項のとおり。`setsid` で GUI から切り離し、標準入出力は `/dev/null`。socketpair の片方を fd 3 で渡し、その上で話す（1 通は 4 バイトの長さ + JSON。fd は SCM_RIGHTS で 64 個ずつ）。
2. **hello**（新 → 古）：新しい serve が話せる引き継ぎの版の一覧。古い serve は自分の渡す版（今は 2）がその一覧にあれば、それを使う（無ければ、引き継がずに断る）。設定の間違いなどで起動できなければ、新しい serve は理由を `error` で返す。版は、手順とデータの形を変えるときに足し、新しい側は前の版もしばらく受け取れるようにする（前の版の serve から引き継げるように）。
   - **版 1**：ワークスペースにプライマリターミナルがあった形（ターミナルの `primary`、ワークスペースの `primary` と、プライマリターミナルの shj の `shj`）。
   - **版 2**（#552）：プライマリターミナルの区別が無い形。この serve が渡すのは版 2 だけで、受け取るのは版 1 と版 2。版 1 を受け取ったときは、`keepOnExit` はそのまま読み（版 1 の serve は、プライマリターミナルのコマンドにだけ付ける）、ワークスペースの `shj`（#551 より前の serve が送る）は、`primary` のペインの shj として読む。終わっているのに残っているターミナル（#552 より前の serve は、分割したターミナルを閉じるのを GUI に任せていた）は、`keepOnExit` のあるものを除いて、引き継いだあとに閉じる。版 1 しか受け取れない serve（#552 より前）には渡さない：渡すにはプライマリターミナルを決めて入れる必要があるが、この serve にはその区別が無い。GUI は自分と同じ版の serve に引き継がせるので、起きるのは #552 より前の GUI が新しい serve につないだときだけで、そのときは `protocol.major` が合わず、引き継ぎを頼む前に `session.hello` が断る。
3. **止める**（古い serve）：状態を変える仕事（GUI の要求・shj の名乗りとペインの頼み・cwd とツリーの見回り・idle の停止）を止め、進んでいるものが終わるのを待つ。待ち受け（`serve.rpc`・`serve-primary.rpc`）の `accept`、名乗った shj の接続の読み、PTY の読みを、読みの期限で止める（閉じない）。止めている間に届いた PTY の出力は PTY に、新しい接続は待ち受けのキューに残る。
4. **state**（古 → 新）と fd：渡すのは次のもの。
   - fd：`serve.rpc` と `serve-primary.rpc` の待ち受け、名乗った shj の接続、生きているシェルの PTY の master。
   - ワークスペース：id・並び・フォーカスしているペイン（`focus`・`focusTerm`。#550）・ペインごとの連携している shj（`shjs`。#551。動いているペイン・ソケット・pid・出しているファイル・その shj のペインとターミナルでないペイン・リンクを向けているか）・フォーカス・id の連番。
   - ターミナル：id・pid・cwd・ワークスペース・終わっても残す印（`keepOnExit`）・大きさ・タイトル・生きているか・リングバッファの中身と `seq`・送ったところと ack・画面の状態の書き出し（`term.attach` と同じ coneko-term の `Terminal::serialize`）。新しい serve は、書き出しを新しいエミュレーターに書いて画面の状態を作り直すので、`term.attach` は引き継ぐ前と同じ画面と `seq` を返す。
   - 名乗った shj の接続で、読んだがまだ行として扱っていない分（行の途中で止めても落とさない）。
   - `serverId`・`startedAt`・`rev`・最後に GUI がつながっていた時刻・ツリーの監視。状態が続くので `serverId` は変えない（GUI は `resume` でつなぎ直して `term.attach` で続けられる）。
5. **ready**（新 → 古）：新しい serve は受け取ったもので状態を作り、自分の pid を返す。作れなければ（ソケットの場所が違うなど）`error` を返す。
6. **go**（古 → 新）：古い serve はここで引き継いだことにする。`server.handover` に返事をしてから GUI の接続を閉じて終わる。シェルに合図は送らず、ソケットも消さない。新しい serve は `go` を受けるか、古い serve との接続が閉じたら、PTY と shj の接続を読み、待ち受けを始める。

- **失敗したとき**：5 より前に失敗したら（新しい serve が `error` を返した・終わった・時間切れ）、古い serve は新しい serve を SIGKILL で止めてから、止めていたものを戻して動き続ける。シェルも画面も GUI の接続も失わない。新しい serve は `go` か接続が閉じるのを待つまで何も読まないので、止められれば何も取らない。
- **GUI の接続と要求**：GUI の接続は渡さない（古い serve が閉じ、GUI は `kisui attach` でつなぎ直す。新しい serve は同じソケットにいる）。引き継ぐ間に届いた要求は待たされ、引き継いだあとは何もせずに `busy`（`data.reason` は `handover`）で断るので、GUI はつなぎ直してから送り直せる。引き継いだあとに届いた通知（`term.ack`）は捨てる（つなぎ直したら `term.attach` で取り直すので要らない）。
- **渡さないもの**：名乗る前の shj の接続と、`serve-primary.rpc` で処理を待っていたペインの頼みは、引き継いだあとに断る（その一瞬に名乗った shj は、連携しない）。git の状態のキャッシュは新しい serve が取り直す。出力の途中で切れたタイトル（OSC 0 / 2）は捨てる。ターミナルでないペイン（動画・画像・PDF）は、開かせた shj の状態としてそのまま渡す（中身は GUI が `media.read` で取るので、serve は持っていない）。
- **シェルの終わりを知る**：引き継いだシェルは新しい serve の子ではないので `wait` できない。PTY の master の読みが終わった（シェルとその子が端末を手放した）あと、プロセスが無くなるまで待ってから `term.exit` を送る（Linux では pidfd を使うので、pid が使い回されても取り違えない）。終了コードは分からないので `code` は無い。終わったシェルにはもう合図を送らない（閉じるときの SIGHUP を、使い回された pid に送らないため）。pidfd の無い macOS では `kill(pid, 0)` で確かめるので、シェルが終わってから確かめるまでの間に pid が使い回されると、終わりに気づかず `term.exit` が届かないことがある（まれ）。古い serve は、引き継いだあと終わるまでの間、自分の子のシェルを刈り取る。
- **環境変数**：新しい serve の環境変数は、古い serve のもの（古い GUI が `kisui attach` に渡したもの）から `KISUI_SHJ_DIR` を外し、`server.handover` の `env` を上書きしたもの。`KISUI_SHJ_DIR` は古い版の shj を指しているので外す（無ければ新しい serve は自分の実行ファイルの隣の shj を使う。Nix のパッケージのように隣に無い配り方では、GUI が `env` で新しい版のフォルダを渡す）。`PATH` なども、変えたければ GUI が `env` で渡す。
- **Linux と macOS**：PTY の読みを止めるのに、読みの期限（`SetReadDeadline`）を使う。creack/pty は ioctl のたびに master を blocking にする（macOS では初めから blocking）ので、`kisui serve` は master を dup して O_NONBLOCK にしたものを使い、大きさの変更も自分で ioctl する。期限が効かない master があると、引き継ぎは止める前に断る（古い serve は動き続ける）。

### GUI の配り方と自動更新（C8）

- リリースの workflow（`.github/workflows/build.yml`。`release.yml` と `nightly.yml` から呼ぶ）が、macOS（Apple シリコン）の署名なしの `.dmg` を作り、Tauri の updater の `latest.json` と一緒に Release に上げる。Linux の AppImage（x86_64・aarch64）は `linux-appimage.yml` が 2 週間に 1 回、最新の安定版に足す。macOS の Intel は作らない。
- 自動更新は AppImage と `.dmg` だけ（cargo の feature `updater`。workflow だけが付ける）。Nix で作る版（`nix build .#kisui-terminal`・home-manager の `programs.shijimi-editor.kisui-terminal`）は付けないので、更新は `nix flake update` と `home-manager switch` で行う。
- 更新は、起動のときに 1 度だけ調べ、新しい版があれば右下に出し、ユーザーが「更新して再起動」を押したときだけ入れ替える（編集中に勝手に起動し直さない）。調べられなかったときは何も出さない。
- 普通の版は `releases/download/kisui-terminal-latest/latest.json`（GUI のリリースのたびに置き換える pre-release `kisui-terminal-latest` のもの。shj のリリースは指さない）、nightly 版は pre-release `kisui-terminal-nightly` の `latest.json` を見る。nightly 版は `tauri.nightly.conf.json` を重ね、名前 `kisui-terminal-nightly` と identifier を変えて普通の版と並べて入れられるようにする。nightly は版の前後を問わず、`latest.json` の版が今と違えば更新とする（`allowDowngrades`）。
- GUI の版は shj の版とは別で、`ui/gui/src-tauri/Cargo.toml` の `version`（workflow は `tauri build --config`、Nix は `TAURI_CONFIG` で入れる）。リモートに入れる shj の版（上の「ssh 越しに shj を起動する」の 1）もこれを使う。
- 署名鍵は minisign で、パスワードは付けない（秘密鍵は 1Password にしか置かないので、足しても守りは強くならない）。workflow は 1Password のサービスアカウントで、ビルドの直前に読む。公開鍵は `tauri.conf.json` の `plugins.updater.pubkey`。

## 4. あとから足せる余地

- **新しいメソッド**は `capabilities` で見分ける。メソッドの意味を変えるときは `protocol.major` を上げる。ワークスペースをフォルダから切り離す変更（「ワークスペース」の節）は `workspace.*`・`term.*` の意味と形を変えるので、`protocol.major` を 1 つ上げる（実装は #448）。文言を `Msg` で送る変更（`screen.update` の文言が文字列から `{key, args}` になる）も形が変わるので、`protocol.major` を 3 に上げた（実装は #466）。画面と入力のメソッドを外した変更（#557）で 4 に上げた。プライマリターミナルの区別を無くした変更（#552。`Workspace.primary` が無くなり、`terms` の意味が変わる）で 5 に上げた。major を上げても、GUI を更新したときに動いている serve のシェルを失わないように、GUI は 1 つ前の major の serve に、切り替えを頼むためだけにつなぐ（3 章の「バージョンの確認」）。

## 5. 決めたことと理由

- **ターミナルは `Screen` に入れない**：`ui/tui/vt` を GUI に持ち込まず、coneko-term の機能をそのまま使える。
- **GUI の編集画面を外し、編集はペインの中の `shj` に任せる（#557）**：TUI と GUI で同じ画面を 2 回作り続けないため。GUI がファイルのペインで `Screen` を描き、キー・IME・マウス・貼り付けを作り直す方式は、TUI に機能が増えるたびに GUI も直す必要があり、揃え続けられなかった。GUI はマシン・ワークスペース・ターミナルのペイン・ファイルツリー（マルチプレクサ）に絞り、GUI にしかできないもの（動画・ブラウザ）だけをペインとして足す。外すと、`kisui serve` が持っていた編集の部品（ワークスペースごとの `core`、画面と入力のメソッド、制御用ソケット、Claude Code 連携、言語サーバーと整形の起動、未保存の編集の `.bk`）も要らなくなる。
- **`protocol.major` を 4 に上げる（#557）**：`view.*`・`screen.*`・`input.*` などを外し、`Workspace.files` を消すため。古い GUI は `incompatible_protocol` になり、GUI が新しい `shj` を入れる流れに乗る（動かない画面を出さない）。
- **`Cmd+J`・``Ctrl+Shift+` `` を外す（#557）**：IDE モードとターミナルモードの切り替えが無くなったので、押すものが無い。右のペインは全部ターミナル（自動で並べる）で、隠す・出すは `Ctrl+Shift+M`（Mac は `Cmd+Shift+Enter`）。
- **リサイズモードは GUI が受けてサイドバーの境目だけを動かす（#557）**：以前は `core` がリサイズモードに入り、GUI に `resize.start` を送っていた。`core` が無いので GUI が直接入る。動かせる境目は、サイドバーとその右のターミナルの間だけになった（ファイルのペインとターミナルの境目、差分とプレビューの分割は無くなった）。
- **`[editor.auto-save] on-switch` を必須にしない（#557）**：`kisui serve` が開いているファイルをどうするかを決めるためだけの設定だった。自動保存を切っても書かなくてよくなり、書いてある設定ファイルが読めなくなるのは避けたいので、値の検査はそのまま残して使わない。
- **ツリーは GUI が持つ状態なので、`Screen` と別の API**：GUI は複数のワークスペースのツリーを同時に持ち、開閉は GUI の状態だから。
- **ターミナルのシェルと始めるフォルダは、GUI が要求ごとに渡す（#485）**：設定を持つのは手元で、リモートの設定ファイルは書き換えない。serve は `[server]` を起動のときに 1 度しか読まず、止めるとターミナルが終わるので、GUI が要求のたびに読み直して渡す。serve の側に「マシンの既定」を送り付けて持たせる形にしなかったのは、持たせた既定と手元の設定が食い違う時間を作らないため。ただし、GUI を通さずに始まるシェルのために、最後に渡されたシェルだけはワークスペースごとに覚える。
- **`kisui attach` と `kisui serve` を分ける**：ssh が切れても状態を残し、つなぎ直しを同じ流れ（`attach` を再実行）にするため。
- **framing は改行区切りの JSON**：ssh の標準入出力に載せやすく、ACP・制御用ソケットと同じ。MessagePack にするときは長さ付きにする。
- **版が違う `kisui serve` は、聞かずに新しい版に引き継がせる（#8）**：`server.handover`（#7）でシェルも画面も消えないので、聞く理由が無い。比べる相手を GUI の版の文字列でなく `kisui attach` が名乗る版にしたのは、`kisui serve` の版と同じ作り方（`buildinfo`）で比べられ、nightly の `version` が `X.Y.Z` だけでも `commit` で見分けられるため。`kisui attach` 自身の実行ファイルの絶対パスは、リモートでは GUI から分からない（`~` の先）ので、`attach` に名乗らせる。
- **ワークスペースの消え方**：[×]（`workspace.close`）か、最後のターミナルのシェルが終わったとき（「ワークスペース」の 11）に消える。`cd` でフォルダが変わっても、ファイルが無くなっても消えない。理由：`cd` はプロジェクトの切り替えで、フォルダが変わるのはワークスペースが替わるのではなく同じ作業の場所が移るだけ。
  - **シェルの終わりで閉じる理由**（#453）：#231 より前は、`kisui serve` のワークスペースがサイドバーの帯 1 本だったので、`exit` で消えると並べた帯が勝手に動いた。そのため「シェルがいなくなっても消えない」と決め、終わったペインに「Enter で作り直す」を出していた。#231 以降、サイドバーに並ぶのは GUI のワークスペースで、`kisui serve` のワークスペースはその中のターミナルのタブ 1 つになった。GUI のワークスペースは、最後のタブが閉じても残る（#307）ので、`exit` でタブを閉じてもサイドバーの並びは動かない。ユーザーが作って名前を付けたもの（GUI のワークスペース）は、いまもユーザーが閉じるまで残る。終わったシェルのタブを残して Enter を待つ理由は無くなった。
  - **`kisui serve` が閉じる理由**：GUI が `term.exit` を受けて `workspace.close` を送る形にすると、GUI がつながっていない間（画面を閉じている・ssh が切れている）に終わったシェルのタブが残り、つなぎ直したときに終わったタブが出る。`kisui serve` が閉じれば、一覧（`workspace.list`）と保存した一覧（`workspaces.json`）からその場で消えるので、どの GUI から見ても、`kisui serve` を起動し直しても戻らない。ペインを閉じるのも `kisui serve` なので、「ほかにターミナルがあるか」と「ワークスペースごと閉じるか」を同じロックの中で決められる。
  - **`kisui serve` を止めるとき**（`server.shutdown`・7 日の idle 停止・SIGTERM）に `kisui serve` が終わらせたシェルでは、ワークスペースを閉じない（閉じると、次の起動で作り直す一覧から消える）。
  - **`kisui pane open` のコマンド**（シェルの代わりに動かしたもの）が終わったときは閉じない。エージェントが、終わったコマンドの出力を `kisui pane read` で読めるように、ペインを出力と一緒に残す（すぐ失敗したコマンドの理由も読める）。`term.restart` は、このペインでシェルを始めるために残す。
- **ワークスペースをフォルダから切り離す**（`workspaceId` をパスから作らない）：同じプロジェクトにワークスペースを 2 つ並べたい（別のブランチの作業、別のターミナルの使い方）。フォルダが ID だと 1 つにしかできず、`cd` のたびに ID が変わって帯が消えて増える。
- **フォルダは、フォーカスしているペインの cwd から求める**（#550）：#550 より前は、ワークスペースの最初のターミナルの cwd だけから決めていた（どのターミナルの cwd からでも決めると、ほかのターミナルで `cd` するたびにワークスペースが動くため）。どのペインも同じに扱う（#552）ために、フォルダを決めるペインを「フォーカスしているペイン」に替えた。フォルダが動くのは、フォーカスを移したときと、フォーカスしているペインが `cd` したときだけなので、ユーザーが見ているペインと、サイドバーのツリーが食い違わない。
- **フォルダをワークスペースの値として持たない**（#550）：フォルダを決めるペインが替わるので、覚えた値は、フォーカスを移すたびに古くなる。ペインごとの cwd だけを持ち、使うときに求めれば、覚えた値と cwd が食い違う状態が無い。
- **`pane.focus` を `workspace.focus` と別の request にした**（#550）：`workspace.focus` は serve 全体で 1 つのフォーカス（ワークスペースの単位）を移し、`rev` を進める。ペインのフォーカスは、フォーカスしていないワークスペースにもあり（タブごとに、最後にキーを向けていたペイン）、ワークスペースのフォーカスを動かさずに知らせたい。項目を足す形にすると、ペインだけを知らせるたびにワークスペースのフォーカスまで動く。
- **新しいタブのフォルダは、GUI が cwd を送らずに、serve が `from` から求める**（#550）：GUI にペインの cwd を配ると、フォーカスしているペインが `cd` するたびに `workspace.changed` が流れ、それでも 1 秒遅れる。serve が頼まれたときに読み直せば、遅れも知らせも無い。分割（`term.create` の `split.target`）と同じ考え方（頼んだペインを指し、cwd は serve が読む）。
- **serve を起動し直したら、ペインを全部戻す**（#550）：それより前は、最初のターミナルだけを戻していた（フォルダを決めるのがそのターミナルだけだったので）。フォルダがペインごとの cwd から求まるようになり、どのペインも同じに扱うので（#552）、「どのペインを戻すか」を選ぶ理由が無くなった。
- **`cd ~`・`cd /` で切り替えない**：プロジェクトの外へ出ただけでファイルを閉じない。次にプロジェクトに入ったときに切り替わる。
- **`cd` でまとめない**：行き先のフォルダにワークスペースがあっても、勝手に 1 つにしない（ワークスペースは [×] でしか消えず、1 対 1 でもないため。2 つに見えるのは、ユーザーが作ったとおり）。
- **ワークスペースのターミナルを、どれも同じに扱う**（#552）：#552 より前は、ワークスペースの最初のターミナルを「プライマリターミナル」と呼んで区別していた（フォルダを決める・shj が連携する・閉じられない・シェルが終わると分割したターミナルの 1 つが昇格する・並べたときに左上の三角 `PrimaryMark` で示す）。#550 でフォルダを、#551 で shj の連携を、フォーカスしているペインから求めるようにしたので、区別する理由が無くなり、残りも無くした。
  - **どのペインも閉じられ、最後のターミナルが閉じるとワークスペースが閉じる**：`term.close`・`kisui pane close`・シェルの終わりのどれでも同じ（`core/server/workspace.go` の `closeTerminalLocked`）。昇格の仕組みは無い。ターミナルでないペイン（動画など）だけのワークスペースは作らない（フォルダも、新しいシェルを始める場所も、ターミナルのペインから求めるため）。
  - **シェルが終わったペインは、どれも `kisui serve` が閉じる**：#552 より前は、分割したターミナルのシェルが終わると、GUI が `term.exit` を受けて `term.close` を送っていた。GUI がつながっていない間に終わったペインが残るので、プライマリターミナルと同じに serve が閉じる形にそろえた（上の「`kisui serve` が閉じる理由」）。
  - **終わっても残すのは、ペインごとの印で決める**：`kisui pane open` のコマンドが終わったペインを残す決まり（`keepOnExit`）は、「プライマリターミナルで、コマンドを動かしている」から、`workspace.create` の `argv` で始めたペインに付く印に変えた。`term.restart` は、印のあるペインだけが受ける（印の無いペインは、終わると serve が閉じるので、始め直すものが無い）。
  - **`Workspace.primary` と `term.list` の `primary` を消し、`protocol.major` を 5 に上げた**：`terms` の意味が「分割したターミナル」から「ターミナルの全部」に変わり、`primary` が無くなる。足すだけの変更ではないので、4 章の決まりどおり major を上げた（#552 より前の GUI が新しい serve につなぐと、`primary` の無い一覧を読んで壊れる。major が違えば、`session.hello` がはっきり断る）。
  - **新しい GUI は、1 つ前の major の serve に、切り替えを頼むためだけにつなぐ**：major を上げるだけだと、GUI を更新したときに、動いている古い serve が `session.hello` を断り、`server.handover` を頼めない（ユーザーが serve を手で終わらせることになり、シェルが消える）。そこで GUI は、major 5 の `session.hello` が `incompatible_protocol` で断られ、`data.protocol.major` が 4 なら、同じ接続で major 4 の `session.hello` を送り直し、`server.handover` だけを頼む（`ui/gui/src/features/sessions/connect.ts` の `PREVIOUS_MAJOR`・`Connection.incompatible`）。この接続では、ワークスペースの一覧を読まず、ペインも出さない。切り替えが済めば、新しい serve に major 5 でつなぎ直す。切り替えを頼めない・断られたときは、古い serve のまま使わず、つながらない理由を出す（「つなぐ・引き継ぐ・切れる」の「バージョンの確認」）。
- **`protocol.major` を上げる**：`workspaceId` の作り方、`term.create` の形、`workspace.list` の形が変わり、古い GUI は正しく動かないため。
- **`workspace.close_files`・`term.cwd` は消す**：前者は「帯だけ残してファイルを閉じる」ためのもので、ワークスペースが勝手に消えなくなったので要らない。後者は、どのターミナルの cwd でもワークスペースが決まった前の設計のためのもの。
- **マシンの一覧は GUI が持つ**：`kisui serve` はマシンの一覧を知らない（自分のマシンのことしか知らない）。「ローカル」の shj も、足した ssh の先の shj も、同じプロトコルで同じように話す。
- **設定ファイルの間違いで起動しない**：知らない項目を黙って捨てると、`start_dir` のつづりを間違えたときに `~` で始まり、原因が分からない。
- **名前の無いファイルを作らない**：ワークスペースがフォルダ未定にもなるので、名前の無いファイルの保存先が決まらない。
- **core と UI の境目は UI の違いを知らない形にする**：core が TUI 専用の機能（ターミナルのパネル、マルチプレクサ、境目のドラッグ、OSC 52、レイアウトの状態）を持つと、別の UI がそれを空の実装で埋めることになり、core が UI の違いを知ってしまう。UI が増えたり変わったりするたびに core を直すことにもなる。そのため core は Port（「1. 中身と TUI の描画の境目」の「core が知る相手は Port だけ」）だけを知り、TUI 専用のものは tui に出す。Port のメソッドは、どの UI でも同じ意味で、戻り値を待たない形に限る。

## 6. GUI の残りの作業（起票する Issue の一覧）

この文書がマージされたあと、この一覧を Issue にした。1 つが 1 PR の大きさ。親は #271。

#557 で GUI のファイルのペインを外したので、B9・B10・B11 の一部と E の系列（ファイルのペイン）、F3（IDE モードとターミナルモード）は、外した印を付けた。GUI はマルチプレクサに絞る方針の Issue は #549〜#557。

**ワークスペースをフォルダから切り離す変更**（「ワークスペース」の節の 1〜18）は、次の Issue で進める（下の表の B7・C5・D1・F1〜F4 は、これらが済んだあとの形で作る）。

| Issue | 中身 | 設計書の番号 |
| --- | --- | --- |
| #446 | 設定ファイルに間違いがあれば起動せず、場所・行・理由を出す | 17 |
| #447 | 名前の無いファイルを作れなくする（`:new` に名前を必須にする） | 18 |
| #448 | shj：ワークスペースをフォルダから切り離し、プライマリターミナルの `cd` でフォルダを切り替える（`workspace.create`・`workspace.close`・`term.restart`、`protocol.major` を上げる） | 1〜7、10、11 |
| #449 | 同じファイルを複数のワークスペースで開いたら、メモリの写しを 1 つにして共有する（#557 で不要になった） | 8 |
| #450 | kisui serve：ワークスペースの一覧を保存し、次に起動したときに戻す | 9 |
| #451 | GUI：「ホストを開く」を「+ マシンを足す」にし、足したマシンだけをサイドバーに出す | 12〜14、16 |
| #452 | GUI：マシンの見出しの [+] でワークスペースを作り、[×] で閉じ、ターミナルをワークスペースごとに出す | 2、7、10、11 |
| #453 | GUI：手元の `config.toml` の `[[gui.machines]]` で既定のマシンを出す | 15 |
| #485 | マシンごとに、ターミナルを開いたときのフォルダとシェルを手元の設定で決める | 「ターミナル」の「Window が決める、始めるフォルダとシェル」、15 |

### A. `internal/ui` の切り離し

手順 P1〜P14（「2. 分けていく順番」）をそのまま Issue にする（表の 1 行が 1 つの Issue）。

### B. shj のサーバーモード

| ID | タイトル | 依存 | 中身 |
| --- | --- | --- | --- |
| B1 | `rpc`：JSON-RPC の型とメッセージの読み書き | なし | 改行区切りの JSON、要求・通知・応答・エラー、`encoding` の差し替え口、テスト用のパイプ |
| B2 | `kisui serve`：`session.hello` / `bye` / `ping` / `server.info` | B1 | 画面を持たないプロセス、Unix ソケット、版の確認、`serverId` |
| B3 | `kisui attach`：切り離して起動する・つなぎ直す・橋渡し | B2 | `@@shj-rpc 1@@`、`setsid`、`flock`、ソケットへのコピー |
| B4 | 7 日で止まる + `config.toml` の `[server]` | B2 | `lastClientAt`、`idle_stop_days`、`server.shutdown`、未保存の扱い |
| B5 | 引き継ぎ（後からつないだ GUI が勝つ） | B2 | `session.superseded`、`not_owner` |
| B6 | ターミナル管理と `term.*` | B2 | PTY、リングバッファ、`term.ack` の流量制御、`term.attach` |
| B7 | ワークスペースの決定と `workspace.*` | B6 | cwd の取得（Linux / macOS）、フォルダ探し、`workspace.changed`（フォルダの切り離しは #448 で作り直す） |
| B8 | ツリーと git の印：`tree.*`・`git.*` | B7 | 1 階層の一覧、監視、`git.changed`、作成 / 名前変更 / 削除 |
| B9 | （#557 で外した）画面の配信：`view.*`・`screen.*`・`theme.get`・`i18n.get`・`blob.get` | P9、P14、B7 | 購読、差分、`ack`、まとめて送る |
| B10 | （#557 で外した）入力：`input.*`・`command.run`・`file.open` | P5、B9 | `seq`、IME、マウス（ペイン内の座標） |
| B11 | （#557 で外した。`shj diff` などはペインの `shj` に届く。#554）制御用ソケットと Claude Code 連携をサーバーモードに載せる | P7d、P7e、B2 | `shj diff` などが動く。`clipboard.write` と `url.open` の通知 |

### C. Tauri アプリの土台

| ID | タイトル | 依存 | 中身 |
| --- | --- | --- | --- |
| C1 | Tauri の雛形、Web 画面のビルド、CI | なし | Linux / macOS でビルド、`nix build` |
| C2 | プロトコルのクライアント（TypeScript） | B1 | 型、要求と応答の対応、通知 |
| C3 | ssh で shj につなぐ | B3、C2 | `ssh` の起動、`~/.ssh/config` のホスト一覧、askpass を GUI で受ける |
| C4 | 自動で再接続、状態の表示 | C3 | 切れたときの再接続、`screen.get`、一覧の状態 |
| C5 | 前回ワークスペースがあったマシンへの自動接続 | C3 | 前回の記録の保存、起動時の接続（足したマシンの一覧は #451。ワークスペースの一覧の保存は shj の側で #450） |
| C6 | リモートに shj を入れる | C3 | 聞く、`uname`、転送、SHA-256、`~/.cache/kisui-terminal/` |
| C7 | 引き継がれたときの表示 | B5、C3 | 「別の GUI に移りました」と、つなぎ直しのボタン |
| C8 | Tauri の updater と配布 | C1 | AppImage、`.dmg`（署名なし）、Nix、nightly の別名、README |

### D. 左の一覧

| ID | タイトル | 依存 | 中身 |
| --- | --- | --- | --- |
| D1 | マシンの見出しと Workspace band | B7、C3 | 一覧、フォーカス、`workspace.focus` |
| D2 | ツリー（アイコン、縦線、git の印） | B8、D1 | `tree.list`、開閉、フォーカスを外しても覚える |
| D3 | 上下に固定する見出しと帯 | D2 | スクロール中の固定、フォーカス外の帯は下に |
| D4 | マシンごとの色 | D1 | 色の決め方と保存、見出しと帯の左端の線 |

### E. ファイルのペイン（#557 で外した）

E1〜E7（画面の状態を描く、キー・IME・マウス・貼り付けを送る、タイトル行・状態行・コマンド行、ポップアップ、診断・行番号の印・インデントガイド、画像・Markdown のプレビュー・差分、ファイルを左右に 2 つ並べる）は、GUI のファイルのペインと一緒に外した。編集はペインの中の `shj` が行う。

### F. ターミナル

| ID | タイトル | 依存 | 中身 |
| --- | --- | --- | --- |
| F1 | coneko-term で 1 つ出す | B6、C2 | `term.*`、流量制御、大きさ |
| F2 | ワークスペースの切り替えでターミナルも切り替える | B7、D1、F1 | そのワークスペースのターミナルに切り替える（#452 で作り直す） |
| F3 | （#557 で外した）ターミナルモード：カードの入れ替え | F1 | ``Ctrl+Shift+` ``、約 0.3 秒の動き |
| F4 | ペインの分割の木と操作 | F1 | 右・下に分けて入れ子にできる（上限なし）。`Cmd+D`・`Cmd+Shift+D`（Linux は `Ctrl+Shift+D`・`Ctrl+Shift+E`）・矢印、ターミナルの `exit` で閉じる（#452。どのペインも同じ。#552） |

### 進める順番

B1・B2・C1・P1・P2 が最初に始められる。P の系列と B の系列はほぼ独立なので並行できる。F は B6 が済んでから。
