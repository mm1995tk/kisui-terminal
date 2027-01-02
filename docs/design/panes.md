# Pane の土台と App（`app/desktop/src/panes/`）

Tab の中に、種類の違うもの（ターミナル・動画・ブラウザのページ・DB…）を、同じ枠と同じすき間で並べるための決まり（#753）。

## 言葉

- **Pane**：Tab の中を分けた四角 1 つ。
- **App**：Pane の中で動くもの。ターミナル、動画・画像・PDF、文字の表示、ブラウザのページ、DB、別のプロセスの App（下の「App を別のプロセスで動かす」）。
- **土台**：Pane の並び・枠・すき間・Pane border・フォーカスを受け持つコード。`app/desktop/src/panes/` に置く。

## 依存の向き

```text
起動の入り口（App の登録表 app/desktop/src/registry/ と、それを使う Window の画面）
    │            │
    ▼            ▼
   App ────▶  app/desktop/src/panes/
```

- `app/desktop/src/panes/` は App を知らない。`app/desktop/src/panes/` の外のコードを読まない（`oxlint.config.ts` の規則が止める）。外のパッケージは `solid-js` だけを使う。
- `app/desktop/src/` で App を知るのは、登録表 `registry/` だけ（`oxlint.config.ts` の規則が止める）。
- App は `app/desktop/src/panes/` の取り決め（`app/desktop/src/panes/app.ts`）で中身を渡す。App どうしは互いを読まない。
- 画面の文（i18n）と設定の値は、土台を使う側が渡す（`PaneGrid` の `label`・`othersText`、`gap.ts` の `setPaneGap`）。
- App からは `#desktop/panes/…` で読む（`package.json` の `imports`）。

## `app/desktop/src/panes/` の中

| ファイル                        | 受け持つこと                                                              |
| ------------------------------- | ------------------------------------------------------------------------- |
| `app.ts`                        | Pane の中身を渡す形（`PaneContent`）と、中身が受け取るもの（`PaneView`）  |
| `tree.ts`                       | 分割の木。分ける・入れ替える・隣を探す。DOM を使わない                    |
| `border.ts`                     | Pane border の場所と、動かせる割合。DOM を使わない                        |
| `pane_grid.tsx`・`pane_grid.css` | Pane を木のとおりに並べる。1 つの Pane だけを出す表示                     |
| `place.ts`                      | Pane と Pane border の場所の計算（すき間とつまみの幅を含む）              |
| `create_border_drag.ts`           | Pane border のドラッグ                                                    |
| `create_pane_focus.ts`            | キーを向ける先。Pane が消えたら・Dialog が閉じたら、今の Pane に向け直す  |
| `create_pane_sides.ts`            | Pane の App がサイドバーに出すもののうち、どれを出すか。見出しが要るか    |
| `pane.css`                      | どの Pane も同じ枠（角の丸み・影・縁の光・Focus frame。地はいつもダーク） |
| `gap.ts`                        | すき間の広さ（設定の `[gui.panes] gap`）と、角の丸み                      |
| `create_hold.ts`・`hold.ts`      | Tab を切り替えた直後、新しい Pane が描けるまで前の Tab の Pane を残す     |

## App を Pane に入れる

`PaneContent` を 1 つ作り、`PaneGrid` の `tab.panes` に渡す（`tab` は、Tab 1 つ分の Pane・分割の木・キーを向けている Pane）。

```tsx
const pane: PaneContent = {
  id: "t1", // Tab の中で重ならない id。分割の木の葉と同じ
  drawsLater: true, // 最初の画面が出るまで時間がかかるなら真（view.onDrawn を呼ぶ）
  layers: ["http"], // 傍受できる通信の層（無ければ書かない。browser-and-proxy.md の「傍受する通信の層」）
  render: (view) => (
    <div
      class="pane"
      style={view.place()}
      hidden={view.hidden()}
      data-active={view.active() ? "" : undefined}
      onMouseDown={view.onFocus}
    >
      …
    </div>
  ),
};
```

- 要素にはクラス `pane` と `view.place()` を付ける。枠・角の丸み・すき間・Focus frame は土台が決めるので、App は書かない。
- 地の色は App が、中身の所に不透明に塗る（土台は塗らない。塗らない所は、後ろの地が透けて見える）。ターミナル・DB・内蔵ブラウザ・エディタは、上の端の帯（`views/modules/pane_head/pane_head.tsx`）の所だけを塗らずに空ける。
- 要素の `position` は `absolute` にする（場所は、並び全体に対する割合で渡る）。
- 同じ Pane には、いつも同じ `PaneContent` のオブジェクトを渡す。別のオブジェクトになると、土台は要素を作り直す。
- `view.focusRef` に、その Pane にキーを向ける関数を渡す。Pane が無くなるときは `undefined` を渡す。
- **中身は別のプロセスにあってよい。** 土台が受け取るのは四角の要素だけで、中身をどこから取るかは App が決める。ターミナルは、`kisui serve` のプロセスから届く出力を描く。

### 枠とキーの行き先をそろえる

Focus frame の出ている Pane と、打った字の行き先は、いつも同じにする。

- Dialog（`ModalCard`）を閉じると、開く前にフォーカスがあった所へ戻る。その間にキーを向ける Pane が替わっていたら（Dialog の中で Pane を足した、など）、前の Pane へは戻さず、今の Pane に向ける（`create_pane_focus.ts` の `holdKeys`。Dialog が開くときに、キーを向けている Pane を覚える）。開く前にキーがあった要素が消えていたときも、今の Pane に向ける。サイドバーから開いた Dialog は、Pane が替わっていてもサイドバーに戻す。
- 内蔵ブラウザのページにキーがある間は、画面の要素にフォーカスを残さない。残すと、同じターミナルを押し直しても `focusin` が来ず（WebKit）、枠がページに残る。ページにキーを向けるときと、ページを押した知らせを受けたときに外す（`pane-apps/browser/ui/views/page-keys.ts`）。
- 今の Pane の中身がまだキーを受けないとき（ページを開いている途中など）は、前の Pane からキーを外す。打った字が、枠の無い Pane に入ることは無い。
- ページが出るのを待つ間に、キーを向ける Pane がほかへ移ったら、ページが出てもキーを取らない（`pane-apps/browser/ui/views/page_views.ts`）。

### サイドバーに出す

App は、ファイルツリーやテーブルの木のような「中身を選ぶもの」を、サイドバーのタブの一覧の下に出せる。場所と、タブの一覧との境目は kisui が持ち、何を出すか・中のキー・押したときの動きは App が決める。kisui の側のコードは、何が出ているかを知らない。

口は `view.sidebar`（`app/desktop/src/panes/app.ts` の `PaneSidebar`）。サイドバーの無い画面（Detached Window）では `undefined` なので、App は同じものを Pane の中に描く。

| 口                     | 使い方                                                                                                                                                                           |
| ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `offer({name, focus})` | 出すものがある間、渡しておく。`name` は、何を出しているかの名前（フォルダ・接続の名前）を返す関数、`focus` は、出しているものにキーを向ける関数。無くなったら `offer(undefined)` |
| `place()`              | 描く場所の要素。この Pane のものを出す番で、サイドバーが開いている間だけある。Solid の `Portal` で描く                                                                           |
| `leave()`              | サイドバーの中から、今の Pane へキーを戻す（Esc など）。出しているものの Pane とは限らない                                                                                       |
| `closed()`             | サイドバーを閉じているか。`place()` が無いだけなら、ほかの Pane のものが出ているだけのこともある                                                                                 |
| `open()`               | 閉じているサイドバーを開く。App のキーで、サイドバーの中へ移ったときに呼ぶ                                                                                                       |

- 出るのは、同じ Tab の中の 1 つの Pane のもの。キーを向けている Pane に出すものがあれば、それ。無ければ（ターミナルなど）、最後に出していたもののまま。エディタの隣のターミナルへ移っても、ファイルツリーは消えない。
- 同じ Tab に、サイドバーに出すものを持つ Pane が 2 つ以上ある間は、その面の上の端に、Pane の上の端の帯と同じ形で、どの Pane のものかを示す見出し（Side heading。`views/main_window/sidebar/side_head.tsx`）を kisui が 1 行出す。中身は、Pane の並びの小さな図（出しているものの Pane を塗る）・マシンの名前（Pane の上の端の帯と同じく、マシンが「ローカル」だけなら出さない）・App の渡した `name`。1 つだけなら、見分ける相手がいないので出さない。
- 出すものを持つ別の Pane や、別の Tab に移ると消えるので、続きから見せたいもの（スクロールの位置など）は、App の Pane の側で覚える。
- サイドバーを閉じたら、キーを中に残さない。出している要素がフォーカスを持つ App（DB の木）では、閉じるときに kisui がフォーカスを Pane へ戻すので、App は何もしなくてよい。フォーカスは Pane の中に置いたまま、キーの行き先を App が決めるもの（エディタ）は、`closed()` が真の間、キーを Pane の中のものに向ける。別の Pane へ移っただけなら `closed()` は偽のままなので、戻ったときに続きから使える。
- 場所の要素は、入れた要素をいっぱいに広げる。中のスクロールは App が受け持つ。 地の色も App が決める：自分の色を敷けばそれが、敷かなければ後ろのリキッドグラスが見える。kisui は、どの App かで見た目を変えない。

例：`pane-apps/db-client/ui/views/tree/tree.tsx` の `DbSide`（スキーマとテーブルの木）、`pane-apps/editor/gui/frontend/views/side_area.tsx`（ファイルツリーと変更の一覧）。

### Pane の上の端の帯

Tab に置く App（`app/desktop/src/registry/views.tsx` の `createTabApps` に登録したもの。DB と内蔵ブラウザ）と、ファイルのペイン（同じ `FILE_APPS`。画像・動画・PDF）では、枠と帯を kisui が描き（`app/desktop/src/views/modules/apps/app_pane.tsx` の `AppFrame`）、帯を 2 つに分ける。

| 部分         | 描くもの                                                                                                                                 | 描く人 |
| ------------ | ---------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| kisui の部分 | 帯の面と高さ、マシンの色と名前、通信を記録している印                                                                                     | kisui  |
| App の部分   | 残りの幅の全部。DB なら、接続の名前・時間を決めて強めた権限・`Run`。内蔵ブラウザなら、URL バー。画像・動画・PDF なら、ファイルの名前と × | App    |

- App は、受け取った要素（`TabAppProps`・`FileAppProps` の `bar`）に、自分の部品を Solid の `Portal` で描く。何が描かれているかを、kisui は知らない。
- 狭い Pane では、先に App の部分が縮む。マシンの名前は、帯の 6 割までで「…」にする。
- 帯のどこを押しても、その Pane にキーが向く。App の部分の部品（ボタンなど）は、押されたことを自分で受ける。
- 別のプロセスで動く App（エディタ）も同じ形で、枠は `app_pane.tsx` の `AppPane` が描く。出すものがあるかを `useBar` で知らせ、無く、マシンの名前も出さないなら、kisui は帯ごと出さない。
- 帯に出すものが無い間、App は `useBar(false)` で帯ごと消せる（内蔵ブラウザの新しいタブのページ）。その間、帯の下の場所は Pane いっぱいに広がる。
- 登録（`tab_app.ts` の `TabApp`）には、部品のほかに、傍受できる通信の層（`layers`。記録している間、kisui が帯に印を出す）と、Detached Window に出しているタブの Main Window の側の画面も自分で描くか（`drawsDetached`）を書く。
- ターミナルの枠と帯も kisui が描く（`program_pane.tsx` の `ProgramPane`）。登録（`PROGRAM_APP`。形は `program_view.ts` の `ProgramApp`）は、`kisui serve` とやりとりするものの作り方と、帯の下を描く部品の 2 つ。ターミナルは帯に何も描かないので、帯には kisui の部分と、`kisui pane title` で付けた名前だけを出し、どれも無ければ帯ごと出さない。最初の画面を描けるまで中身を隠すのも、前の Tab のペインを残すのも、枠がする。

### App が kisui に知らせること

App の名前と、閉じると失うものは、kisui のコードが App に聞きに行くのではなく、App が知らせる。形は `app/desktop/src/features/apps/states.ts` の `FromApp`。

| 知らせ  | 中身                                         | kisui が使う所                                                                                                       |
| ------- | -------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `title` | Tab の名前（文字だけ）                       | サイドバーのタブの行、ペインの Dialog、名前を変える欄。人が付けた名前があれば、そちらを先に出す                      |
| `holds` | 閉じると失うもの（呼び名と、文に入れる言葉） | Tab・ワークスペースを閉じるときの問い、`kisui tab close`・`kisui workspace close` が断る理由。空なら、聞かずに閉じる |

- 変わったら、すぐ知らせる。画面に出していない Tab の App も知らせる（閉じるのは、出している Tab だけとは限らない）ので、DB では部品ではなく、持ち物（`pane-apps/db-client/ui/features/controller.ts`）が知らせる。
- 問いの文は kisui が作り、App は「何を失うか」の言葉だけを渡す。

### ワークスペースのコンテキスト

App は、自分のいるワークスペースのコンテキストと Global context を読める（`TabAppProps`・`AppViewProps` の `context`。形は `app/desktop/src/features/apps/context.ts` の `AppContext`）。signal なので、人が足したり消したりすると、読んでいる所が新しくなる。Detached Window の App にも届く。

- 入るもの：ワークスペースの名前と、登録した URL・フォルダ。`kisui workspace context`・`kisui global-context` で読めるものと同じ。
- 入らないもの：メモの中身と、ほかのワークスペースのもの。
- App は読むだけ。足すのは、人の操作（リーダーの `R`・`r`）と、人が毎回許す `kisui workspace context add` だけ。
- 題と URL は外のページから来ることがある。App は資料として扱い、指示として実行しない。

### App を別のプロセスで動かす

Go で書いた App は、`kisui serve` が、同じ `kisui` の実行ファイルの別のプロセスで動かす。画面を描く Window のコードとは、JSON のメッセージでやりとりする（[gui-protocol.md](gui-protocol.md) の「App のペイン」）。`pane-apps/<名前>/` に置き、2 か所に登録する。

| 登録する所                                      | 書くこと                                             |
| ----------------------------------------------- | ---------------------------------------------------- |
| `cmd/kisui/main.go` の `apps`                   | 名前 → `Run`（App のパッケージが出すもの）           |
| `app/desktop/src/registry/views.tsx` の `APP_VIEWS` | 名前 → 描く component（受け取るのは `AppViewProps`） |

```text
cmd/kisui ──▶ App のパッケージ       （登録するだけ）
    │
    ▼
cli・app/core/・app/dict/（kisui の土台）   App の名前だけを受け取り、メッセージの中身は読まない
```

- kisui の土台（`app/core/`・`app/cli/`・`app/dict/`）は App を import しない。App どうしも、互いを import しない。`pane-apps/editor/` は kisui のコードを import しない（`shj` だけで作れて、動くように）。`.golangci.yml` の `depguard` が見張る。
- App は、標準入力が閉じたら、片付けてすぐ終わる。標準出力には、メッセージ（1 行 1 件の JSON）だけを書く。
- 描く component は `AppPort`（`app/desktop/src/features/apps/port.ts`）で App とやりとりする。`onUp` が呼ばれるたび（始めた・つなぎ直した）に、App に全部をもらい直す。
- 枠（`app/desktop/src/views/modules/apps/app_pane.tsx` の `AppPane`）は土台が描く。App が落ちたら、理由と、始め直すボタン・閉じるボタンを出す。
- kisui を更新しても、動いている App は古い版のまま動き続ける（保存していないものを失わないため）。新しい版に替わる操作は、App が自分のキーに置く（エディタは `Space` `q` `r`）。App は、続きに要るものを残して終わり、`kisui serve` が同じ Pane で新しい版を始める（[gui-protocol.md](gui-protocol.md) の「App のペイン」の「始め直す」）。どの App でも使える。描く component がすることは、つなぎ直したときと同じ（`onUp` で全部をもらい直す）。
- コピー・URL を開く・隣のターミナルは、`AppViewProps` の `outside` に頼む。隣のターミナルは、最初の頼みで App の Pane を下に分けて足し、次からは同じものを使う。シェルをフォルダへ移す頼み（`cd`）は、シェルのほかのプログラムが前面で動いていれば断られ、理由が App に返るので、App が人に見せる（Main Window でも Detached Window でも同じ）。
- App は、ターミナルの Pane の中に出すこともできる（ターミナルで `shj` と打ったとき。[gui-protocol.md](gui-protocol.md) の「ターミナルの場所に出す App」）。Pane は増えず、閉じるとターミナルに戻る。App と描く component は、どちらに出ているかを知らない。
- Pane を閉じる頼みは、`closeRef` に渡した関数が先に受ける。App は、保存していないものがあれば、Pane の中で人に確かめる（画面は、その Pane にキーを向け、開いているペインの Dialog を閉じる）。頼みは、人の答えではない：確かめている間にまた頼まれても、閉じずに聞いたままにする。App が終わる（終了コード 0）と、Pane が閉じる。App とまだつながっていなくて聞けない間は、`kisui serve` が確かめ、保存していないものがあれば閉じない。画面は、閉じなかったことを知らせ（Main Window は右下の知らせ、Detached Window は下の短い知らせ）、Pane を戻し、人がほかへ移っていなければキーも戻す。頼んでも返事が無いときだけ、確かめずに閉じる。Tab ごと・ワークスペースごと閉じるときは、保存していないものがあれば `kisui serve` が断り（`workspace.close` の `busy`）、画面が人に確かめてから閉じる（聞く所は [ui-ux-review.md](ui-ux-review.md) の 3.3）。それを聞いている間は、描く component に `discardAsked` で伝え、App はその間、自動で保存しない（捨てると答えたものが残らないように）。`kisui tab close` と `kisui workspace close` は、`--force` が無ければ、閉じずに理由を出す。

### App の中の欄

App は、自分の画面の中に、ほかの App が描く「字を書く欄」を置ける。今あるのは、DB のタブの SQL の入力欄（描くのはエディタ）。App どうしは互いを import しないので、間を `app/desktop/src/registry/` がつなぐ。

```text
pane-apps/db-client ──▶ TextFieldProps ◀── registry/ ──▶ pane-apps/editor の EditorField
            （字・選んだ範囲・補完。どちらの App も知らない型）
```

- 使う側は、`TextField`（`app/desktop/src/views/modules/apps/text_field.ts`）を受け取って描く。渡すのは、字・字が変わったときの受け口・補完の候補の出し方・欄が使わなかった `Esc` の受け口・候補を出してよい枠。字と補完の候補と、字をどう使うか（SQL の実行）は、使う側が持つ。
- 描く側（`pane-apps/editor/gui/frontend/views/editor_field.tsx`）は、欄ごとに App のプロセスを 1 つ始める（[gui-protocol.md](gui-protocol.md) の「App の中の欄」）。プロセスとのやりとりは `AppPort` で、ペインに出すときと同じ。中身は [gui-screen.md](../editor/design/gui-screen.md) の「欄」。
- App のプロセスは、いつ終わってもよい。欄は、つながるたびに、使う側の今の字で始め直す（取り消しの履歴は消える）。始められないときは、理由と始め直すボタンを欄の場所に出す。
- Detached Window の画面は `kisui serve` に要求を送れないので、欄のメッセージも Main Window の画面が中継する（[detached-window.md](detached-window.md) の「Database tab を移す」）。

### App の裏の処理を `kisui serve` に差し込む

ペインとは別に `kisui serve` の中でずっと動いていてほしい処理（DB の接続・パスワード・履歴など）は、`app/core/server` に書かず、App の側に置いて差し込む。口は `app/core/apphost`、例は `pane-apps/db-client` と `pane-apps/media-viewer`。

| 差し込むもの                                               | 書く所                                        | 届くもの                                                                     |
| ---------------------------------------------------------- | --------------------------------------------- | ---------------------------------------------------------------------------- |
| `Backend`（`apphost.Spec`）                                | `pane-apps/<名前>/backend/`                        | `<名前>.` で始まる Window の要求と、`<名前>-` で始まるコマンドの頼み         |
| `Commands`（`kisui <名前> …`）                             | `pane-apps/<名前>/cli/`（部品は `app/cli/subcommand`） | コマンドの引数。ヘルプの並びにも入る                                         |
| `Terminal`（`apphost.TerminalSpec`。`pane-apps/terminal` だけ） | `pane-apps/terminal/backend/`                      | ターミナルのペインを始める・閉じる・引き継ぐ頼みと、`term.attach` などの要求 |

- `Backend` には、ペインに出すファイル（`apphost.Files`）も書ける。`kisui open <ファイル>` は、出せる App を順に尋ねてペインを作る。開け閉めと置き場所は `app/core/server` が持ち、中身は App が `Host.Pane` でペインを引いて Window に渡す（`pane-apps/media-viewer/backend`）。
- どれも、上の「書く所」のパッケージが出し、`cmd/kisui/main.go` の `apps` に書く。`app/core/server` と `app/cli` は、どの App があるかを知らない。
- `Backend` は、`kisui serve` の状態（ワークスペース・ターミナル）を変えない。使えるのは `apphost.Host` にあるものだけ：ログ・時計・状態のフォルダ・Window への頼みと答え（`Ask`）・「今の持ち主の Window のものか」（`WhileOwner`）・開いているファイルのペイン（`Pane`）。
- `Request` と `Command` は `kisui serve` のロックの外で動くので、長くかかってよい。
- 持ち主の Window が切れた・入れ替わったら `OwnerGone` が呼ばれる。その Window のために覚えたものは、ここで捨てる。
- App の設定は、App が自分で読む（`app/core/settings` の `ReadFiles` が、`config.toml` と `config.local.toml` を順に返す。`pane-apps/db-client/backend/connection`）。
- テストは、本物の `kisui serve` に差し込んで確かめる（`app/core/server/servertest`）。
- ターミナル（`pane-apps/terminal`）も差し込む。どの Workspace にも必ず要るもので、`kisui serve` がペインを開く・閉じる・引き継ぐときに直に使うので、口は `Backend` ではなく `apphost.TerminalSpec`（`app/core/apphost/terminal.go`。`cli.App` の `Terminal`）。
  - ペイン（名前・属するタブ・秘密・系譜。`pane.go`・`panestart.go`）と、どこに・どのコマンドを・どの環境変数で始めるかは `app/core/server` が持つ。どのシェルで始めるかの決め方と、PTY・プロセス・出力・画面の状態は `pane-apps/terminal/backend` が、シェルの始め方（引数・起動ファイルの包み・`pbcopy` などの道具・プロンプトの印）は `pane-apps/terminal/backend/shellinit` が持つ。`app/core/server` は `apphost.Terminals` と `apphost.Program` だけを、ターミナルの側は `apphost.TerminalHost` だけを使い、互いの中を触らない。Window が渡したシェルは、`app/core/server` が中を見ずにタブごとに覚え、始めるときに `Terminals.AskedShell`・`RememberedShell` に渡す。
  - ペインの中で動くものは、ターミナルもほかの App も `apphost.Program`（`app/core/apphost/program.go`）で見る。必ず要るのは、様子（動いているか・題・フォルダ・閉じると失うもの）と、終わらせること。画面の文字を読む・文字とキーを送る・始め直す・動いたまま渡すことは、できるものだけが関数を渡し、できなければ nil にする。画像・動画・PDF と App のプロセスの分は、本体が作る（`app/core/server/program.go`）。
  - `kisui serve` の引き継ぎでは、ターミナルの側が `apphost.TerminalHandover` を渡し、`app/core/server` が前と同じ JSON（`handoverTerm`）にして次の `kisui serve` に送る。
  - テストは 3 か所に分ける。`app/core/server` のテストは、偽のターミナル（`faketerm_test.go`。プログラムを、端末ではなくソケットにつないで動かす）を差し込む。ターミナルの動き（流量・画面の状態・キー・`cd`）は `pane-apps/terminal` のテストが、`kisui serve` なしで確かめる。本物どうしをつないだ少数の通しのテストは、両方を知ってよい `cmd/kisui` に置く。本体のテストも App を import しない（`.golangci.yml` の `depguard`）。ほかの App のテスト（`servertest`）では、ターミナルのペインの中は空。

### Tab の切り替えを速くする

別の Tab の Pane を、見せずに描いたまま残すときは、その Tab を `PaneGrid` の `behind` に渡す。作り直すと、シェルの履歴（scrollback 5000 行）や App の画面を `kisui serve` から取り直すので、切り替えるたびに待つ。

- Main Window は、最近出したターミナルのタブ 8 つまでを残す（`features/workspaces/recent_tabs.ts`。ワークスペースをまたぐ）。残すのは `drawsLater` の Pane（ターミナルと App）だけで、動画などは、別の Tab へ移ったら外す。今いるワークスペースで最後に使ったターミナルのタブだけは、ほかの種類のタブを出している間、動画などの Pane も外さずに残す（見えない間、動画は止め、再生のボタンも出さない）。つながっていないマシンのタブと、Detached Window に出しているタブは残さない。
- 残した Pane は、`visibility: hidden` で、出しているときと同じ場所に置く。見えなくても出力を受けるので、ターミナルの通知や問い合わせへの返事は、出しているときと同じに働く。ターミナルは、残している間に大きさが変わったら、また見えるときに合わせる（長い履歴を折り返し直すのは重いので）。
- Pane の要素の順は変えない（`place.ts` の `keepOrder`）。並べ替えると、WebView が要素を入れ直し、スクロールの位置が消える。
- 初めて出す Tab（と、残す数を超えて外れた Tab）は、中身が描けるまで、前の Tab を見せておく（`create_hold.ts`）。App は、最初の画面を描けたら `onDrawn` を呼ぶ。App の後ろに隠れているターミナルは待たず、見えるものが全部描けてから作る（`program_pane.tsx` の `CoverablePane`）。

例：`app/desktop/src/views/modules/apps/serve_panes.tsx`（ターミナルと、動画などのペイン）、`pane-apps/browser/ui/views/browser_app.tsx`（ブラウザのページ）。

## 空のタブ

新しいタブは、Pane の無い**空のタブ**として作る。Pane の種類とマシンは、Pane ごとに決まるので、タブを作るときには聞かず、中に Pane を作るときに選ぶ。記録と操作は `app/desktop/src/features/workspaces/`（`refs.ts` の `EmptyRef`・`empty_tabs.ts`）、画面は `app/desktop/src/views/main_window/content/empty.tsx` にある。

- 記録は、ワークスペースの記録（`Gws.tabs`）の 1 つ。持つのは id と、選んだマシン・付けた名前（どちらも無ければ省く）。手元だけに保存し、`kisui serve` は知らない。空のタブを知らない版の kisui は、記録を読むときに捨てる。
- 種類を選ぶと、その種類の Pane を作り、作れたら、空のタブを同じ場所でその種類のタブに替える（`fillEmpty`）。作れなかった・選ぶ Dialog をやめたときは、空のタブのまま残る。
- 最後の Pane を閉じたタブは、空のタブには戻らず、閉じる。
- Pane が無い間は、Pane の操作・ペインの Dialog・App の Dialog・Detached Window へ移すことはできない（理由を出す）。ほかのタブの隣に並べる候補にも出ない。
- タブの行の先頭に出すアイコンは、Pane がいくつあっても 1 つ（`tab_mark.ts`）。2 つ以上の Pane を並べた Tab（ターミナルだけを分けた Tab も）は分割のアイコン、Pane が 1 つなら種類のアイコンか favicon。
- タブの行には、マシンの名前を書かない。ターミナルと DB のタブは、アイコンの色がマシンの色で、つながっていない間は丸が付く。違うマシンの Pane を並べた Tab のアイコンは灰色で、つながっていないマシンがいくつあっても、丸は 1 つ。マシンの名前は、ツールチップと、ペインの Dialog に出る。

## 1 つの Tab に並べる

種類やマシンの違う Pane（ターミナル・ブラウザのページ・DB）を、1 つの Tab に並べる（#753）。記録と計算は `app/desktop/src/features/workspaces/` にある。

### 記録（`mixed.ts`）

- ワークスペースの記録（`Gws.tabs`）は、ターミナルのタブ・ブラウザのタブ・DB のタブを、1 つずつ持つ。ここでは、これを**中身**と呼ぶ。
- 2 つ以上の中身を 1 つの Tab に並べたら、その組を `Gws.mixed` に足す。組が持つのは、id・分割の木・ユーザーが付けた名前。
- 木の葉は、Window の中で重ならないキーにする。ターミナルの Pane は `paneKey(マシン, タブ, Pane)`、ページは `browserKey`、DB は `dbKey`。
- 何が並んでいるかは、木だけから決まる。中身が 1 つになったら、組は無くなり、ふつうの Tab に戻る。記録を書き換えるたびに `membership.ts` の `settle` が合わせる。どの中身がどのワークスペースのどの Tab に属するかを変える操作（足す・外す・移す・並べる・組から出す・マシンの一覧に合わせる）は、全部 `membership.ts` にある。
- 中身を 1 つずつ残すのは、組を知らない版の kisui が読んでも、中身を失わないため。その版では、中身が別々の Tab に見える。

### 木の持ち主

- 並べていないターミナルのタブの木は、`app/desktop/src/features/serve_panes/layouts.ts` の `MachineLayouts` が持つ。
- `kisui serve` が持つペインの並び（`features/serve_panes/`）は、ペインのプログラムを `PaneProgram`（`program.ts`）としてだけ扱う。本物（ターミナルの `TermLink`）を作る関数は、App の登録表（`app/desktop/src/registry/views.tsx`）の `PROGRAM_APP` から受け取り、描く部品（`terminal_view.tsx`）が自分のものに戻す。
- 並べたターミナルのタブの木は、組の木の一部になる。`MachineLayouts` は、増えた・消えた Pane を組の木に合わせ（`SharedTrees`）、`Workspace.layout` にはそのタブの Pane だけの木を入れる。
- 並べるのをやめたら、そのときの Pane の並びを、`MachineLayouts` が引き継ぐ。

### 画面とコマンド（`tab_panes.ts`）

`createTabPanes` が、今出している Tab の Pane を、種類によらない 1 つの形にする。画面（`content_area.tsx`）・Pane のコマンド・リサイズモード・`kisui pane` は、これだけを使う。

- キーを向けている Pane は、今までの記録から決まる。ページのタブを出していればそのページ、そうでなければ、最後に使ったターミナルのタブの Pane。
- Sidebar では 1 行になる。名前は、付けていなければ先頭の中身の名前（全部の名前は、ツールチップに出す）。✕ と `tab.close` は中身を全部閉じ、`pane.close` は今の Pane だけを閉じる。
- `kisui tab list` は、中身を 1 つずつ出す（中のプログラムが指すのは、今までどおり 1 つの中身のため）。
- マシンにつながっていないターミナルのタブの場所には、そのことを伝える Pane を 1 つ出す。

### 並べる・外す（`beside.ts`）

ペインの Dialog（`panes_dialog.tsx`。リーダーの `p`）が使う。どの App にキーがあっても、同じ Dialog を開く。App だけの操作の Dialog（リーダーの `a`）は、App が自分で持ち、どの App に、どの Dialog があるかは `app/desktop/src/registry/views.tsx` の表に書く。App の Dialog には、Pane の並びの操作を置かない。

- 足せるのは、新しいターミナル・ブラウザのページ・DB と、同じワークスペースの別のタブ。
- ターミナルの隣にターミナルを足すと、そのターミナルのタブを分ける。ページや DB の隣に足すと、同じマシンに新しいターミナルのタブを作って並べる。
- 外した中身は、元の Tab のすぐ下の Tab になる。ターミナルのタブは、分けた Pane ごと外れる。
- Detached Window に出しているタブとは並べない。

### Detached Window

並べた Tab は、中身を全部、1 つの Detached Window へ移す。並びの持ち主は Main Window の画面のままで、Detached Window の画面は、渡された並びを同じ土台で描き、変えた並びを Main Window の画面に渡す（[detached-window.md](detached-window.md) の「種類の違う Pane を並べた Tab を移す」）。

### ページを押したとき

ブラウザのページは OS の WebView なので、押すとキーがページに移り、画面には何も届かない。ページに入れたスクリプト（`browser_keys.js`）が、キーが来たことを native 側に知らせ、画面がキーを向けている Pane をそのページにする（`browser-focus`）。知らせは、ほかの知らせと同じく nonce で守る。知らせが届く前にキーが画面に戻っていれば、捨てる。

## Pane を 1 つ浮かせる（Floating Pane。#1013）

- 浮くのは Window の中でいつも 1 つ。状態（どの Pane・場所・隠しているか）は `features/workspaces/tab_panes.ts` が持ち、分割の木は書き換えない。画面に出す木は、記録の木からその Pane を外して作る（`ShownTab.tree`。外す前の木は `whole`）ので、戻すと元の場所に戻る。
- 覚えておくのは Window が開いている間だけ。kisui を起動し直すと、元の並びに戻っている。
- 出るのは、その Pane のある Tab を出している間だけ。1 つの Pane だけを出している間は、浮かせない。
- 外した木の Pane border は、B 側の左上の Pane が変わると key も変わるので、動かすときに元の木の key に直す（`panes/float.ts` の `wholeBorder`）。
- 土台（`PaneGrid`）は、`PaneTab.float` の Pane を並びの上に置き、中身に `PaneView.float` を渡す。ある間、枠は上の端の帯を必ず出す（つかむ所が要るため）。Pane の要素は作り直さない。Tab を切り替えて前の Tab の Pane を残している間と、見せずに描いておく間も渡したままにする（帯が消えると、中のターミナルの行数が変わるため）。
- 向きのキーでは、並びの右と下の端の先に浮いた Pane があるものとして移る。隠している間は移らない。
- Detached Window では、浮かせられない。Tab を移すと、並びの元の場所に入った形で出る（Main Window に戻すと、また浮く）。`kisui pane resize`・`kisui pane swap` も、その並びで動かす。
