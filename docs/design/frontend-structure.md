# Window の画面のコードの配置（`app/desktop/src/`）

kisui-terminal の デスクトップアプリ（`app/desktop/`）の画面（Solid + TypeScript）を、どこに何を置くかと、どちら向きに依存してよいかの決まり。#313 で決めた（親は #312）。

- 仕組みは Solid + TypeScript + Vite のまま。DDD の 4 層は持ち込まない。
- Rust（`app/desktop/native/`・`app/desktop/src-tauri/`）と、Go の `kisui`・shijimi-editor との取り決め（`docs/protocol.md`）は、この配置の外にある。
- ファイルを足す・移すときは、この文書の決まりに合わせる。決まりの一部は、テストが見張る（下の「テストが見張ること」）。

## 3 つの置き場

| 置き場            | 持つもの                                                         | 例                                                                          |
| ----------------- | ---------------------------------------------------------------- | --------------------------------------------------------------------------- |
| `views/`          | 表示と入力。画面の部品、専用の CSS、表示用の状態、キーの受け取り | サイドバー、ターミナルのペイン、Dialog、境目のドラッグ、キーの行き先        |
| `features/`       | 機能の状態・操作・規則。画面にも Tauri にも触らない              | 接続、ワークスペースとタブ、ブラウザのタブのページ、ツリー、コマンドの表    |
| `infrastructure/` | 外とのやりとりの実装                                             | Tauri の native 側の命令と知らせ、kisui serve との JSON-RPC、webview の記録 |

Pane を並べる土台（どの App でも使う、分割の木・並び・枠）は、`panes/` に置く。App からは `#desktop/panes/…` で読む。決まりは [panes.md](panes.md)。`features/` が読んでよいのは、`panes/` の規則（`.ts`）だけで、画面の部品（`.tsx`・`.css`・`app.ts`）は読まない。

Tab に並べる App（ターミナル・ブラウザ・DB・画像と動画と PDF）だけのコードは、根の `pane-apps/` に置く（下の「App の置き場」）。

App と Window の両方が使う画面の部品と見た目は、根の `support/ui/` に置く（下の「画面の部品（`support/ui/`）」）。

`index.tsx` は起動と、外への頼みの本物の組み立てだけを持つ。App を知るのは、App の登録表 `registry/` だけ。`i18n/` は画面の文の表（App だけの文は App の中）、`assets/` は同梱する絵のライセンス。

## 配置

```text
app/desktop/src/
  index.tsx                 # 起動と、外への頼みの本物（infrastructure/）の組み立て
  registry/                 # App の登録表。`#pane-apps/…` を読むのはここだけ（App を足すときに直すのはここ）
    views.tsx               # App の名前 → 画面の部品、どの App に、どの Dialog（リーダーの a）があるか
    tab_apps.ts             # Main Window の、Tab に置く App（内蔵ブラウザと DB）の持ち物を作り、kisui の持ち物とつなぐ
    detached.tsx            # Detached Window の、Tab に置く App
    os.ts                   # Tab に置く App が外に頼むことの本物
  panes/                    # Pane を並べる土台（panes.md）
  views/
    ports.ts                # 画面が外に頼むことの束（Ports）と、それを部品に配る文脈
    main_window/            # メインウィンドウ
      page.tsx              # 入口。機能の持ち物と表示用の状態を作り、部品を並べる（動きは書かない）
      layout.tsx            # 割り付け（サイドバー・境目のつまみ・右のペイン・上に重ねるもの）
      layout.css
      keys.ts               # 受けるキー（リーダー・Shortcut・リサイズモード）
      focus.ts              # キーの行き先を移す（ターミナル・ページ・App がサイドバーに出したもの）
      replay_key.ts         # 移っている間に打たれたキーを、移った先のターミナルかエディタに打ち直す
      pane_resize.ts        # 境目の大きさとサイドバーの開閉（値の決まりは panes.ts）
      sidebar/
        sidebar.tsx
        workspaces/         # Workspace band と、中のタブの行
        switcher/           # Workspace switcher（サイドバーの中で選ぶ。リーダーの w・t）
        app_side.ts         # App がサイドバーに出すものの置き場（panes.md の「サイドバーに出す」）
        side_head.tsx       # その上の、どの Pane のものかの見出し
      content/
        content_area.tsx
        proxy/              # プロキシのパネル（通信の一覧と中身。#409）
      notifications/        # 右下の知らせ、トースト、新しい版の知らせ
      commands/             # リーダーの案内
      mascot/               # リーダーの案内を運ぶキャラクター
      config_error.tsx      # 手元の設定ファイルに間違いがあるときの画面
      dialogs/              # 上に重ねて出す Dialog。機能ごとに 1 つ
        sessions/           # 接続先を足す・管理する・認証
        workspaces/         # 作る・閉じる・タブを移すとき
        tab_window.tsx      # ペインの Dialog（リーダーの p）と、App の Dialog（リーダーの a）を出す所（App の Dialog は `pane-apps/` の中）
        clipboard/          # メインウィンドウの中の履歴・読み取りの許可の確認
        workspace_context/  # Workspace context（リーダーの r・g。#607）と、kisui workspace context add を許すかの確認
        file_transfer/      # ファイルの転送を許すかの確認
        mic/                # マイクを使うのを許すかの確認
        mascot/             # キャラクターを選ぶ
        settings/           # 設定（リーダーの `,`）と、その Shortcut
    detached_window/        # Detached Window（Main Window から移したタブを 1 つ表示する、別の Window。#606。設計は detached-window.md）
      page.tsx              # 入口。Main Window の画面が渡す並びのとおりに、Pane を並べる
      program_outside.ts    # ターミナルの部品に渡す、この画面でできること（ProgramOutside）
    clipboard_window/       # ほかのアプリを使っている間でも、デスクトップから呼び出す、クリップボードの履歴の Window
      page.tsx
    modules/                # 画面をまたいで使う、機能の知識を持つ部品
      apps/                      # App のペインの枠（AppFrame・AppPane・ProgramPane）と、App の画面の部品との取り決め（view.ts・tab_app.ts・file_app.ts・program_view.ts）
      commands/             # キーの一覧（`?` の Dialog）
      clipboard_history/
        history_panel.tsx   # 履歴の一覧（メインウィンドウの Dialog と、外から開く履歴の Window の両方が使う）
        paste_target.ts     # 履歴から貼る先（ターミナルと App の画面が登録する）
      panes_dialog/         # ペインの Dialog（ペインの名前・種類・マシンを見て、選ぶ・閉じる）
      pane_head/            # Pane の上の端の帯（マシンの色と名前・通信を記録している印）
  features/
    sessions/               # 接続（Session）、マシンの記録、接続の状態の文、CLI の `kisui machine` の受け持ち（`machine-commands.ts`）
    workspaces/             # GUI のワークスペース、フォーカス、サイドバーの行の組み立て、CLI の `kisui workspace` の受け持ち（`workspace-commands.ts`）、CLI の `kisui pane focus` などの受け持ち（`pane-commands.ts`）
      tabs/                 # 中のタブ（ターミナル・ブラウザ・DB）の追加・削除・並び順・選択、CLI の `kisui tab` の受け持ち（`tab-commands.ts`）
    serve_panes/            # kisui serve が持つペインの並び（分け方・フォーカス・名前・場所に重ねる App）と、Detached Window への中継。プログラムの中身は知らず、`program.ts` の `PaneProgram` で扱う
    proxy/                  # プロキシのパネル（#409）：Pane 1 つの通信を kisui serve のプロキシに通す、一覧と中身、CLI の `kisui proxy panel` などの受け持ち（`proxy-commands.ts`）
    apps/                        # App のプロセスとのやりとりの口（`port.ts` の `AppPort`。中身の形は App が決める）
    clipboard/              # クリップボードの読み取りの許可、履歴、CLI の `kisui clipboard history` の受け持ち（`history-command.ts`）
    workspace_context/      # Workspace context（#607）：ワークスペースごとの URL・パス・メモ（#612）の項目と決まり、足す・消す・開く・コピー、メモを書く・プレビューする、Dialog のキー、kisui workspace context（読む・人に聞いて足す）
    file_transfer/
    mascot/                 # キャラクター、CLI の `kisui mascot` の受け持ち（`mascot-commands.ts`）
    settings/               # 設定の画面：変えられる設定の一覧と値の決まり、読み書き、中のキー
    updates/
    scale/                  # 表示の大きさ
    commands/               # コマンドの表（リーダーの木と既定の Shortcut。`commands.ts`）と、そこから作るもの（今効く Shortcut `shortcuts.ts`・キーの受け方 `key_route.ts`・案内と `?` の一覧の行 `guide_rows.ts`）、キーの書き方、コマンドを動かす、Window に頼む CLI の受け口（`window_run.ts`。#511）、Window 全体に効く Command の CLI の受け持ち（`global_commands.ts`・`notice-commands.ts`）
    compose.ts              # 機能の持ち物（各 controller）を作って、互いをつなぐ
    key_value_store.ts      # 小さな記録の読み書きの受け口（機能をまたいで使う）
    url_open.ts             # URL のクリックの読み方と、開いてよい URL
    batcher.ts              # native 側への頼みを、順を保ってまとめて送る
    os_notify.ts            # OS の通知を出してもらう口（機能をまたいで使う）
    problem.ts              # 「できなかったこと」の知らせの形（機能をまたいで使う）
  infrastructure/
    tauri/                  # TypeScript から Rust（app/desktop/native/）を呼ぶ受け口
    rpc/                    # kisui serve との JSON-RPC（取り決めの型・エラーコード・クライアント）
    storage/                # webview の localStorage
  i18n/
  assets/
```

### 画面の部品（`support/ui/`）

App（`pane-apps/`）と Window（`app/desktop/src/`）の両方が使う、どちらの知識も持たない部品と見た目。

```text
support/ui/
  components/               # 部品。1 つの種類ごとにフォルダを分ける。使い方の決まりは design-system.md
    badge/                  # 札
    button/                 # ボタン
    card/                   # ダイアログの枠と中の部分
    confirm/                # 確かめる問い（行の中・ダイアログ）と、答えるキー
    glass/                  # リキッドグラスの面
    input/                  # 入力欄、選択肢の欄、その場の入力欄
    key_guide/              # キー操作のヒントと、ダイアログの Key footer
    popup_menu/             # 右クリックのメニュー
  behaviors/                # 部品ではない、画面の動きの処理（やめるキー、フォーカスが外れたか、呼ぶ回数の間引きなど）
  styles/                   # 共通の色・余白・字（theme.css はパレット、tokens.css は役割の名前、字の定義）
  assets/                   # 同梱する字
  ime.ts                    # かな漢字変換のキーの見分け方
```

- `components/` の直下にファイルを置かない。部品の `.tsx`・CSS・見本・テストと、その部品だけのキーの判定は、その部品のフォルダにまとめる。どの部品のものでもない処理は `behaviors/` に置く。
- ファイルとフォルダの名前、コンポーネントの分け方は、根の `AGENTS.md` の "File names of TypeScript" と "UI components"。
- 読むときの名前は `#support/ui/…`。`support/ui/` の中どうしは、相対のパスで読む。
- **`support/ui/` は、このリポジトリのほかのコードを読まない**（`oxlint.config.ts` の規則が止める。見本とテストは除く）。要るものは、使う側が渡す：
  - 画面の文は props で渡す（`support/ui/` は i18n を引かない）。
  - Dialog を閉じた後のキーの戻し方は、起動のときに `index.tsx` が `setDialogKeys` で差し込む（`behaviors/dialog_keys.ts`）。
- マシンや通信の記録のように、kisui の言葉を知っている部品は、`support/ui/` ではなく `app/desktop/src/views/modules/` に置く。
- `features/` と `infrastructure/` が `support/ui/` から読んでよいのは、`ime.ts` だけ。

### App の置き場（`pane-apps/`）

Tab に並べる App のうち、Window の画面のコードを持つものは、根の `pane-apps/` に App ごとのフォルダを持つ（#753）。

```text
pane-apps/
  terminal/                 # ターミナルの出力と画面のつなぎ、ターミナルのペインの中
  browser/                  # ブラウザのページの操作、ブックマーク、ダウンロード、URL バー、ページ内検索、新しいタブのページ、CLI の `kisui browser` の受け持ち
  db-client/                # SQL の入力欄と結果、接続を選ぶ・足す、パスワードを聞く、スキーマの木、CLI の `kisui db open` などの受け持ち
  media-viewer/             # 画像、動画、PDF
  editor/                   # shijimi-editor（Go）。この文書の決まりが当たるのは gui/frontend/ だけ

pane-apps/<名前>/                  # その App に要るものだけを、直下に並べる
  ui/                       # 画面のコード（TypeScript）
    features/               # 状態・操作・規則。`app/desktop/src/features/` と同じ決まり
    views/                  # 表示と入力。`app/desktop/src/views/` と同じ決まり
    infrastructure/         # 外への頼みの本物（Tauri の native 側の命令と知らせ）。今あるのはブラウザと DB
    i18n/                   # その App だけが使う画面の文（話題ごとのファイルに、日本語と英語を並べて書く）と、それを引く `T`（index.ts）。どの App にもある
  native/                   # Tauri の native 側（Rust の crate）のうち、その App の部分。kisui の native 側（app/desktop/native/）だけを使う
  backend/                  # `kisui serve` の中で動く、裏の処理（Go）。画面は知らない
  cli/                          # コマンド（Go）。今あるのは DB の `kisui db`
  extension/                # ブラウザだけ。パスキーのログインを内蔵ブラウザに戻す、Firefox の拡張機能（docs/browser-extension.md）
```

- **App どうしの構成は、そろえなくてよい。** App は互いに独立しているので、要る部品だけを置く。ほかの App にあるからという理由でフォルダを足さない。
- 使い方（画面・コマンド）をまとめるだけのフォルダは作らない。中身が 1 段深くなるだけで、何も分けないため。
- `pane-apps/editor/` は、単独でも動くプログラムなので、自分の構成を持つ（[pane-apps/editor/AGENTS.md](../../pane-apps/editor/AGENTS.md)）。画面のコードは `gui/frontend/` にある。

- 読むときの名前は、`#pane-apps/…`（App）・`#desktop/…`（`app/desktop/src/`。Pane の土台は `#desktop/panes/…`）・`#support/ui/…`（画面の部品）。`package.json` の `imports` で決めている。同じ App の中と、`app/desktop/src/` の中どうしは、相対のパスで読む。
- **App は、ほかの App を読まない。** 2 つの App が使うものは、App の外（`app/desktop/src/` か `support/ui/`）に置く。
- **App の画面の文は、その App の `i18n/` の表に置く。** kisui や別の App も使う文（`button.cancel` など）と、kisui が持つコマンドの表・キーの一覧の文（`leader.…`・`place.…`）は、`app/desktop/src/i18n/` の表に置く。App の `T`（画面のコードの `i18n/index.ts`）は、両方の表から引く。同じキーを両方に置かない（`tools/checks/window/sentences.ts`）。
- **native 側（Rust）も同じ分け方にする。** App の画面のコードの `infrastructure/` が呼ぶ命令は、その App の `native/` にある。kisui 自身の native 側は `app/desktop/native/` で、App のことは知らない。両方をつなぐのは、起動の入口 `app/desktop/src-tauri/` だけ（`Cargo.toml` の依存で決まる）。
- `pane-apps/editor/gui/frontend/` は、Go の shj が別のプロセスで編集し、送ってくる画面の形を描く。やりとりする型は `pane-apps/editor/gui/schema/wire.ts` にある。取り決めは [gui-screen.md](../editor/design/gui-screen.md)。
- App は、画面（`views/main_window/`・`views/detached_window/`・`views/clipboard_window/`）と登録表（`registry/`）を読まない。画面から要るものは、props で受け取る。
- **`app/desktop/src/` で App（`#pane-apps/…`）を読むのは、登録表 `registry/` だけ**（見本の `*.stories.tsx` は除く）。ほかのコードが App に頼むことと、App から知ることは、`features/apps/` に型として書き、登録表がそれを満たすものを渡す。

置き場の名前についての決まり：

- `views/` の直下は、Window 1 つにフォルダ 1 つ（`main_window/`・`detached_window/`・`clipboard_window/`）と、どの Window も使う部品（`modules/`）。
- `views/detached_window/` は Detached Window の画面。メインウィンドウ・クリップボードの履歴の Window とは互いに読まない。状態（webview の記録）を書かず、`kisui serve` にも自分ではつながない（[detached-window.md](detached-window.md)）。`views/main_window/dialogs/`（ペインの Dialog と App の Dialog）とは別のもの。
- `views/main_window/` はメインウィンドウ全体。`views/clipboard_window/` は、kisui-terminal の外から開くクリップボードの履歴の Window。メインウィンドウの中の Dialog（ダイアログ）は `clipboard_window/` に置かない。
- `views/main_window/` の直下は、画面のどこか（サイドバー・中身・知らせなど）で分ける。上に重ねて出す Dialog は `dialogs/` の下に、機能ごとに置く。
- 画面全体の分け方の名前に、`workspace`（アプリのワークスペースと取り違える）・`workbench`・`global`・`popups`・`daemon`・`screens` は使わない。`views/main_window/dialogs/workspaces/` と `views/main_window/sidebar/workspaces/` は、アプリのワークスペースそのものの部品なので、この名前でよい。
- `layout.tsx` と `page.tsx` は置き方の決まりで、Next.js や自動のルーティングを入れたのではない。`layout.tsx` は割り付けだけ、`page.tsx` は何を出すかを持つ。
- `features/workspaces/tabs/` は、ターミナルのタブ・ブラウザのタブ・DB のタブを合わせたタブ全体の、追加・削除・並び順・選択を持つ。`pane-apps/browser/ui/features/` は、ブラウザのタブ 1 つずつのページの操作・ブックマーク・ダウンロードを持つ。`pane-apps/db-client/ui/features/` は、DB のタブ 1 つずつの中身（書きかけの SQL・結果）と SQL の実行を持つ。

## 部品をどこに置くか

- 部品、専用の CSS、表示用の状態、Storybook の stories は、使う所の近くに置く（同じフォルダ）。単体テストは、コードと同じファイルに書く。複数の部品をつないで確かめるテストは、`tests/`（`app/desktop/tests/`・`pane-apps/<名前>/ui/tests/`・`pane-apps/editor/gui/frontend/tests/`）に置く（根の `AGENTS.md`）。stories の足し方は [storybook.md](storybook.md)。
- 同じ画面の中で 2 か所が使う部品は、その 2 か所にいちばん近い共通の親のフォルダに置く。例：タブの行（`sidebar/workspaces/tab_row.tsx`）は、サイドバーが、ふだんも Workspace switcher（`sidebar/switcher/`）を開いている間も使う。
- 画面をまたいで使う部品のうち、機能の知識を持つもの（履歴の一覧など）だけを `views/modules/` に置く。機能の分け方をそのまま `views/modules/` に写さない。
- 機能の知識を持たないボタン・入力欄・ダイアログの枠・メニューは `support/ui/components/`、部品ではない画面の動きの処理は `support/ui/behaviors/`、共通の色・余白・字は `support/ui/styles/` に置く。値・状態・部品の使い方の決まりは [design-system.md](design-system.md)。
- スクロールの位置・キーの行き先・Dialog や欄の開閉のような表示用の状態は、画面の近く（`views/`）に残す。機能の規則を画面の部品に戻さない。

## 依存の向き

```text
index.tsx ──▶ views ──▶ features ◀── infrastructure
    │           │                         ▲
    │           ▼                         │
    ├──▶ registry ──▶ pane-apps/<名前>         │
    └─────────────────────────────────────┘
```

- `views/` は `features/` の状態と操作を使う。
- `features/` は、`views/` にも、`registry/` にも、`infrastructure/tauri/`・`infrastructure/storage/` にも、Tauri の API（`@tauri-apps/*`）にも依存しない。
  - 例外は `infrastructure/rpc/` だけ。kisui serve との取り決め（型・エラーコード）と、輸送路を受け取って動く JSON-RPC のクライアントで、Tauri に触らない。輸送路（native 側への読み書き）は `NativeApi` で受け取る。
- 外への頼みは、機能の近くにインターフェースを置き、`infrastructure/` がそれを満たす。本物を選んで渡すのは `index.tsx` だけ。App の分の本物は App の画面のコードの `infrastructure/` にあり、`registry/os.ts` がまとめて `index.tsx` に渡す。

| 頼むこと                                            | インターフェース（機能の近く）                                                                                             | 本物                                             |
| --------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------ |
| 接続（ssh・kisui attach）と設定                     | `features/sessions/native.ts` の `NativeApi`                                                                               | `infrastructure/tauri/native.ts`                 |
| 小さな記録                                          | `features/key_value_store.ts` の `KeyValueStore`                                                                             | `infrastructure/storage/local_storage.ts`         |
| 内蔵ブラウザのタブ                                  | `pane-apps/browser/ui/features/os.ts` の `BrowserOs`                                                                            | `pane-apps/browser/ui/infrastructure/browser.ts`      |
| Detached Window に置いた内蔵ブラウザのタブのページ  | `pane-apps/browser/ui/features/detached_page.ts` の `DetachedPageOs`                                                             | `pane-apps/browser/ui/infrastructure/detached_page.ts` |
| Detached Window に置いた Terminal tab の中継        | `features/serve_panes/` の `detached_relay.ts` の `TermRelayOs`（Main Window の画面）・`detached_relay-client.ts` の `DetachedTermOs`（Detached Window の画面） | `infrastructure/tauri/detached_term.ts`           |
| OS のクリップボード                                 | `features/clipboard/clipboard_bridge.ts` の `ClipboardOs`                                                                   | `infrastructure/tauri/clipboard.ts`              |
| クリップボードの履歴・履歴の Dialog                 | `features/clipboard/history.ts` の `ListClipboardHistory`・`ClipboardPopupOs`                                              | `infrastructure/tauri/clipboard_history.ts`       |
| マイク（ssh 先の `kisui arecord` に音を渡す。#717） | `features/mic/mic.ts` の `MicCapture`                                                                                      | `infrastructure/audio/microphone.ts`             |
| Workspace context の読み書き                        | `features/workspace_context/store.ts` の `WorkspaceContextOs`                                                              | `infrastructure/tauri/workspace_context.ts`       |
| ターミナルのファイル転送                            | `features/file_transfer/transfer.ts` の `TransferOs`                                                                       | `infrastructure/tauri/transfer.ts`               |
| OS の通知                                           | `features/os_notify.ts` の `ShowOsNotification`                                                                             | `infrastructure/tauri/notify.ts`                 |
| 外部ブラウザ                                        | `features/url_open.ts` の `OpenUrlExternally`                                                                               | `infrastructure/tauri/open_url.ts`                |
| 表示の大きさ                                        | `features/scale/scale.ts` の `ApplyScale`                                                                                  | `infrastructure/tauri/scale.ts`                  |
| キャラクター                                        | `features/mascot/mascot.ts` の `MascotOs`                                                                                  | `infrastructure/tauri/mascot.ts`                 |
| 新しい版                                            | `features/updates/store.ts` の `UpdatesOs`                                                                                 | `infrastructure/tauri/updates.ts`                |
| 設定の画面（設定ファイルの値）                      | `features/settings/controller.ts` の `SettingsOs`                                                                          | `infrastructure/tauri/settings.ts`               |

`index.tsx` はこれらを `Ports`（`views/ports.ts`。機能が使う分は `features/compose.ts` の `FeaturePorts`）にまとめて、メインウィンドウの `page.tsx` に渡す。`page.tsx` は機能の持ち物を作るときに引数で渡し、奥の部品（ターミナルのペインなど）には文脈（`usePorts()`）で配る。Tauri の無い所（テスト・Storybook。[storybook.md](storybook.md)）では、偽物を渡せば動かせる。

## メインウィンドウの組み立て

機能の持ち物（`features/` の `create…`）を作って互いをつなぐのは `features/compose.ts` の `createFeatures`。`views/main_window/page.tsx` はそれを呼び、この画面の表示用の状態（`keys.ts`・`focus.ts`・`pane_resize.ts`・知らせ・Dialog の開閉）を作り、部品に渡す。どちらにも動きは書かない。

| 持ち物                                                                                          | 受け持つこと                                                                                                                                                                                                       |
| ----------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `features/sessions/controller.ts`                                                               | マシンを足す・外す・名前を変える、つなぐ・切る・つなぎ直す、ssh の質問                                                                                                                                             |
| `features/sessions/session.ts`                                                                  | マシン 1 台との接続。つなぐ・つなぎ直す・新しい版に切り替える・kisui を入れる。機能の要求と知らせは、中身を知らずに、今の接続で送る・受ける（`request`・`notify`・`on`）                                           |
| `features/sessions/serve_workspaces.ts`                                                          | マシンの `kisui serve` のワークスペースの一覧とフォーカス、作る・閉じる・名前を変える・フォーカスを移す頼み（`session.ts` の接続を使う。接続の側はこれを知らない）                                                 |
| `features/sessions/workspace_list.ts`                                                            | マシンのワークスペースの一覧とフォーカスを、届いた知らせと返事から更新する決まり（状態は持たない。持つのは `serve_workspaces.ts`）                                                                                  |
| `features/workspaces/controller.ts`                                                             | ワークスペースのフォーカス、作る・並べ替える、今いるワークスペースで出している中身（`shownContent`。画面・コマンド・App は、出しているものの種類をこれで決める）                                                   |
| `features/workspaces/switching.ts`                                                              | ターミナルのタブへ移る（kisui serve の返事を待つ・後から頼んだものが前のものに代わる）                                                                                                                             |
| `features/workspaces/moving.ts`                                                                 | 移る返事を待っている途中の状態と、その変わり方（純粋な関数。続けて移るときに数え始める所・打ったキーの行き先・移れなかったときに戻すページ）                                                                       |
| `features/workspaces/shown_pages.ts`                                                             | ワークスペースごとに、どのページのタブを出しているか。出すものを替える入口は `controller.ts` の `showChosen`（人が選んだ。返事を待っている移動はやめる）と `showByRule`（決まりで替えた。移動は続ける）の 2 つだけ |
| `features/workspaces/pane_events.ts`・`pane_requests.ts`                                          | ペインの中のコマンド（`kisui pane`・`kisui tab` など）の頼みを、種類ごとに受け持つ所へ渡し、答えを返す。頼みの中身の読み方は `pane_requests.ts`                                                                     |
| `features/workspaces/typeahead.ts`                                                              | ターミナルのタブへ移っている間に打たれたキーを取っておき、移った先に打ち直す（移れなければ捨てる）                                                                                                                 |
| `features/workspaces/closing.ts`                                                                | ワークスペースを閉じる（失うものを聞く・途中で断られたら止める・閉じたあとに隣へ移る）                                                                                                                             |
| `features/workspaces/membership.ts`                                                             | どの中身がどのワークスペースのどの Tab に属するかを変える決まり（足す・外す・移す・並べる・組から出す・マシンの一覧に合わせる）。並べた組と、最後に使ったターミナルのタブも、ここで合わせる（状態は持たない）      |
| `features/workspaces/close_consent.ts`                                                           | 閉じてよいと人が承認したことを、中身ごとに持つ（ワークスペースと Tab の両方の閉じる操作が使う。外へ出た中身は、承認から外す）                                                                                      |
| `features/workspaces/renaming.ts`                                                               | ワークスペースの名前を変える                                                                                                                                                                                       |
| `features/workspaces/tabs/controller.ts`                                                        | タブを足す・選ぶ・並べ替える                                                                                                                                                                                       |
| `features/workspaces/tabs/closing.ts`                                                           | タブを閉じる（失うものを聞く・途中で断られたら止める）。行の ✕・CLI・ペインを閉じる操作の、対象の違いもここに書く                                                                                                  |
| `features/workspaces/tabs/renaming.ts`                                                          | タブの名前を変える                                                                                                                                                                                                 |
| `features/workspaces/after_close.ts`                                                             | 閉じたあとに出す中身と、最後に使ったターミナルのタブを、閉じる前の並びと残った中身から決める（状態は持たない）                                                                                                     |
| `features/workspaces/detached_choice.ts`                                                         | Detached Window の画面が、Main Window から並びを受けたあとに出すものを決める（状態は持たない）                                                                                                                     |
| `features/workspaces/last_tab.ts`                                                                | 選んでいるタブ（ターミナルでも、ページでも）を覚え、起動したときに戻る（ssh の先のタブは、マシンにつながってから）                                                                                                 |
| `pane-apps/browser/ui/features/tabs-store.ts`・`pages.ts`                                             | ブラウザのタブの中身、URL を開く、ページが開いた・閉じた Dialog、ページ内検索                                                                                                                                      |
| `pane-apps/browser/ui/features/bookmarks-store.ts`・`downloads.ts`                                    | ブックマーク、ダウンロード                                                                                                                                                                                         |
| `pane-apps/db-client/ui/features/controller.ts`                                                      | DB のタブの中身（書きかけの SQL・結果）、接続を選ぶ Dialog、SQL の実行と取り消し、パスワードを聞く                                                                                                                 |
| `features/proxy/controller.ts`                                                                  | 今の Pane をプロキシに通す・やめる、傍受する層を切り替える、パネルの開閉、通信の一覧と選んだ通信の中身（#409）、要求を書き換えて送り直す（#410）、要求を途中で止めて流す・書き換える・捨てる（#411）               |
| `features/serve_panes/term_port.ts`                                                              | ターミナルへの頼みを接続で送る口。古い `kisui serve` との違いと、手元の設定のシェルを付けるのを済ませる                                                                                                            |
| `features/serve_panes/controller.ts`                                                            | フォーカスしているワークスペースのペイン、隠す・分ける                                                                                                                                                             |
| `features/commands/run.ts`                                                                      | コマンドの表のコマンドを動かす（リーダーの葉と Shortcut）                                                                                                                                                          |
| `features/commands/window_run.ts`                                                                | Window に頼む CLI（`kisui tab`・`kisui workspace`・`kisui browser`・`kisui machine`・`kisui pane focus` など）を、名前ごとの受け持ちに渡す（#511）                                                                 |
| `features/commands/global_commands.ts`・`notice-commands.ts`・`features/mascot/mascot-commands.ts` | Window 全体に効く Command の CLI（`kisui sidebar`・`kisui scale`、`kisui notice`、`kisui mascot`。#517）の受け持ち                                                                                                 |

持ち物どうしは互いを呼ぶ（接続の知らせでフォーカスを直す、など）。先に作る側には、後で作る側を呼ぶ関数を渡す（`compose.ts` の `hooks` や `() => …`）。機能が画面の側に頼むこと（キーを向ける・スクロールを戻す・Dialog を出す）は、`FeatureUi`・`CommandUi` の形で `page.tsx` が渡す。

画面から、対応する部品・機能・外への頼みをたどる例：

| 画面                            | 部品（`pane-apps/` のほかは `views/main_window/` から）                         | 機能（`pane-apps/` のほかは `features/` から）                                                              | 外への頼み                                        |
| ------------------------------- | -------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------- |
| サイドバーの帯とタブの行        | `sidebar/workspaces/`                                                      | `workspaces/`・`workspaces/tabs/`                                                                      | `KeyValueStore`、`NativeApi`                      |
| ターミナルのペイン              | `pane-apps/terminal/ui/views/`・`pane-apps/media-viewer/ui/views/`                   | `pane-apps/terminal/ui/features/`・`serve_panes/`・`clipboard/`・`file_transfer/`                           | `ClipboardOs`・`TransferOs`・`ShowOsNotification` |
| ブラウザのページ                | `pane-apps/browser/ui/views/`                                                   | `pane-apps/browser/ui/features/`                                                                            | `BrowserOs`                                       |
| プロキシのパネル                | `content/proxy/`                                                           | `proxy/`                                                                                               | `NativeApi`（kisui serve へ）・`BrowserOs`        |
| マシンのダイアログ・足す Dialog | `dialogs/sessions/`                                                        | `sessions/`                                                                                            | `NativeApi`                                       |
| Workspace switcher              | `workspaces/`                                                              | `sidebar/switcher/`                                                                                    | `KeyValueStore`                                   |
| リーダーの案内・キーの一覧      | `commands/`、キーを受けるのは `keys.ts`                                    | `commands/`                                                                                            | —                                                 |
| ペインの Dialog                 | `views/modules/panes_dialog/`                                              | `commands/`（種類の決め方）・`serve_panes/`（ペインの地図と操作）                                      | `NativeApi`（kisui serve へ）                     |
| App の Dialog（DB）             | `dialogs/`                                                      | `commands/`（種類の決め方）・`pane-apps/db-client/ui/features/`（結果のタブの行と、タブの操作）             | `NativeApi`（kisui serve へ）                     |
| App の Dialog（ブラウザ）       | `dialogs/`                                                      | `commands/`（種類の決め方と、ページへの操作 `runBrowserOn`）・`browser/`（操作の行と、今できない理由） | `BrowserOs`                                       |
| クリップボードの履歴            | `dialogs/clipboard/`、外から開く履歴の Window は `views/clipboard_window/` | `clipboard/`                                                                                           | `ListClipboardHistory`・`ClipboardPopupOs`        |
| Workspace context の Dialog     | `dialogs/workspace_context/`                                               | `workspace_context/`                                                                                   | `WorkspaceContextOs`                              |

## CSS の並び

CSS は部品ごとのファイルに分けてあり、ビルドすると、部品を import した順に並ぶ。同じ強さの規則は後のものが勝つので、CSS を持つ部品の import の順を変えると、見た目が変わりうる。順を保つ所には、コメントで書いてある（`page.tsx`・`content/content_area.tsx`・`sidebar/sidebar.tsx`・`sidebar/panes.tsx`）。

## 決まりを確かめるもの

`npm run lint`（oxlint。規則は `oxlint.config.ts`）が、書いた時点で止めるもの：

- 依存の向き：`features/` は画面と外の実装を読まない、Tauri の API は `infrastructure/` だけ、App を読むのは `registry/` だけ、App はほかの App を読まない、`panes/` と `support/ui/` は自分の外を読まない。どの規則にも名前の無い新しいフォルダには、一番厳しい決まりが当たる
- webview の記録（`localStorage`・`sessionStorage`・`indexedDB`）を読むのは `infrastructure/` と `index.tsx` だけ
- 変換のキーは `support/ui/ime.ts` の `isComposingKey` で見分ける（`isComposing`・`keyCode` を直に読まない）
- サイドバーの `zoom: 0.84` の中では、画面の値を `app/desktop/src/views/main_window/css_zoom.ts` の `screenBox`・`screenPoint` で読む（`getBoundingClientRect`・`clientX`・`clientY` を直に読まない）。CSS に書く前に `screenToCss` を通したかは、レビューで見る

`npm test` が確かめるもの：

| テスト                                      | 確かめること                                                                                                                                                                 |
| ------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `tools/checks/window/css_classes.ts`         | 同じクラス名を、2 つ以上の CSS ファイルが飾っていない（読む順で見た目が変わるため。CSS Modules は見ない）                                                                    |
| `tools/checks/window/window_show.ts`         | Dialog の `<Show>` が `keyed`（閉じる操作が機能の持ち物にあるものも見る）                                                                                                    |
| `tools/checks/window/composing_key.ts`       | Enter・Esc を見るファイルが、`isComposingKey` を呼ぶ                                                                                                                         |
| `tools/checks/window/detached_window.ts`     | `features/` に、Detached Window を作る口が無い（`kisui` コマンドから Window を増やせないように）                                                                             |
| `tools/checks/window/startup_background.ts` | 起動時の背景の色が、CSS・`index.html`・`tauri.conf.json`・ターミナルで同じ                                                                                                   |
| `tools/checks/window/pane_gap.ts`           | Pane のすき間・余白・角の丸みが、CSS・画面の計算・native 側で同じ                                                                                                            |
| `tools/checks/window/fonts.ts`              | 字の並びが CSS とターミナルで同じで、どの Window の画面も字の土台を読む                                                                                                      |
| `tools/checks/window/keys_only.ts`          | ターミナルとエディタの見えない入力欄に、`data-keys-only` が付いている                                                                                                        |
| `tools/checks/window/hidden_chars.ts`       | 見えない字（文字の向きを変える字など）を、そのまま書いていない                                                                                                               |
| `tools/checks/window/page_overlay.ts` | ブラウザのページの上に重なる部品に `data-overlay` の印が付いている。CSS の `--pane-page-inset` が、ページを内側に寄せる幅（`pageInset`）と同じ |
| `tools/checks/window/editor_grid.ts` | エディタの画面の行の高さが CSS と計算で同じで、桁の幅に CSS の単位 `ch` を使わず、桁の数の決まった文章を CSS で切らない |
| `tools/checks/window/file_names.ts` | ファイルとフォルダの名前が小文字で、`xxx.test.ts` が無い（名前の決まりは根の `AGENTS.md`） |
| `tools/checks/window/icon_ids.ts` | ファイルツリーの絵の中の id が、絵の名前で始まる（同じ画面に並ぶほかの絵と重ならない） |
| `app/desktop/tests/`                             | 機能の持ち物のつなぎ（`features/compose.ts`）。偽の native 側（kisui serve と内蔵ブラウザの代わり。`support/`）につないで、起動・移る・閉じる・タブを足す・プロキシなどの流れが通ること。流れごとに 1 ファイル |

リポジトリの決まりを、ソースを読んで確かめる検査は、`tools/checks/` に置く（プロダクトのコードの隣に置かない）。既製の lint かコンパイラで止められるものは、そちらに任せる。
