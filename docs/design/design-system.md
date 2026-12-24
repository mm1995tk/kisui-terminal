# デザインシステムの基礎（Window の画面）

kisui-terminal の Dialog（`ui/gui/src/`）の、共通の色・余白・字・状態と、共通の部品の使い方の決まり。#315 で作った（親は #312）。

- 基準は実装。値は `ui/gui/src/ui/styles/tokens.css`、部品は `ui/gui/src/ui/components/` にあり、アプリと Storybook（[storybook.md](storybook.md)）は同じものを読む。見本だけの部品は作らない。
- この文書は、実装に書けないこと（何に使うか・使わないか・意味）を持つ。値そのものは書き写さない（`tokens.css` と Storybook の `styles/Tokens` を見る）。
- 画面全体の点検の結果と、画面をまたぐ共通ルールは [ui-ux-review.md](ui-ux-review.md)（#306）。まだ決まっていないことは、下の「#306 との対応」に「未確定」と書き、今の見た目と手順のまま残す（案は ui-ux-review.md の 5 章）。

## 最初のセットと、後に回したもの

最初のセットは「Dialog（カード）とボタン」。真ん中に出す Dialog と右下の知らせは 18 のファイルで使われ、いちばん広く共有されている。
そのうち、意味の決まりが #306 の未確定に触れないものだけを、部品として決めた。

| 入れたもの                               | 実装                                                                                                                   | Storybook                                                        |
| ---------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| 共通の値                                 | `ui/styles/tokens.css`（読み取りは `tokens.ts`）                                                                       | `styles/Tokens`（色・状態・余白・字・角）                        |
| 状態の決まり                             | `tokens.css` の `--state-*`・`--connection-*`、この文書                                                                | `styles/Tokens/States`、`components/Button` の各状態             |
| ボタン                                   | `ui/components/Button.tsx`・`button.css`                                                                               | `components/Button`                                              |
| Dialog の枠と中の部分                    | `ui/components/Card.tsx` の `ModalCard`・`CardBody`・`CardTitle`・`CardText`・`CardError`・`CardActions`、`card.css`   | `components/ModalCard`                                           |
| 入力欄（形だけ）                         | `ui/components/Field.tsx` の `Field`・`Input`                                                                          | `components/Field`                                               |
| 選択肢の欄（数が決まっていて少ないもの） | `ui/components/ChoiceField.tsx`（キーの決まりは `features/commands/choiceKeys.ts`）、`card.css`                        | `components/ChoiceField`                                         |
| その場の入力欄                           | `ui/components/InlineInput.tsx`・`inline-input.css`                                                                    | `components/InlineInput`                                         |
| 確かめる問い                             | 行の中は `ui/components/ConfirmInline.tsx`、Dialog は `ConfirmCard.tsx`。キーの決まりは `confirmKey.ts`、`confirm.css` | `modules/closing/CloseCard`・`main-window/db/DbConnectionPicker` |
| キー操作のヒント                         | `ui/components/KeyHints.tsx` の `KeyHints`・`Kbd`、`key-hints.css`                                                     | `main-window/sessions/MachineDialog` など、ヒントのある Dialog   |
| Dialog の Key footer（共通フッタ）       | `ui/components/KeyFooter.tsx` の `KeyFooter`（#306）                                                                   | 同上                                                             |
| 組み合わせた Dialog                      | 下の「組み合わせの例」の Dialog                                                                                        | `main-window/…`                                                  |

Dialog と知らせの下のボタンは `Button` を使う（`button` に CSS のクラスを付けて直に書かない）。Dialog の中の見出し・本文・ボタンの並び・入力欄も、`Card.tsx` と `Field.tsx` の部品を使う。

`ui/components/` には、1 つの役目の部品（ボタン・Dialog の枠と中の部分・確かめる問い・入力欄・その場の入力欄・キー操作のヒント）だけを置く。部品を組んだ Dialog（ワークスペースを閉じる確認など）は、使う所（`ui/main-window/…`）に置く。

名前を変える操作（ワークスペース・タブ・マシンの名前）は、Dialog を出さず、名前を出している行をその場の入力欄（`InlineInput`）にして行う。Enter で決め、Esc でやめ、フォーカスが外れてもやめる。断られたら、入力欄の下に理由を出し、開けたままにする。

「どのキーで何をするか」のヒントは、どこでも `KeyHints` で出す（キーを並べたあとに何をするかの字。項目は横に流して折り返す）。Dialog では、Key footer（`footer`）に `KeyFooter` を置き、今効く操作を見出し付きの行で出す（下の「共通フッタ」）。行の中にキーを 1 つだけ出すときは `Kbd` を使う。`kbd` に CSS のクラスを付けて直に書かない。

後に回したもの（順は決めていない。サイドバーとワークスペースの Issue（#303・#311・#307・#308）で使う所から進める）：

| 部品                                     | 今の実装                        | 後に回した理由                                                                |
| ---------------------------------------- | ------------------------------- | ----------------------------------------------------------------------------- |
| Dialog の一覧の行                        | `.card-row`・`.card-rows`       | 使う Dialog が多く、行の中身がまちまち                                        |
| 状態の丸                                 | `.state-dot`                    | サイドバーの見出しと合わせて決める                                            |
| チェックボックス・小さいアイコンのボタン | `.card-check`                   | 使う所が 1〜2 か所。増えたときに部品にする                                    |
| 右下の知らせ                             | `Notices.tsx`（`.card-notice`） | 知らせは Esc で閉じる Dialog ではない。閉じる操作の形は未確定                 |
| サイドバーの帯・タブの行・境目           | `sidebar/`                      | 境目の見た目は #303 で決めた（`PaneBorder.stories.tsx`）。帯・タブの行は #311 |

`tokens.css` の外の CSS（サイドバー・ツリー・ブラウザなど）は、まだパレット（`--gh-*`）を直に読む。その部品を直すときに、役割の名前に移す。

## 置き場

| ファイル                                            | 持つもの                                                                                                                |
| --------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `ui/styles/theme.css`                               | パレット（生の色。GitHub Dark）。`--gh-*`                                                                               |
| `ui/styles/tokens.css`                              | 役割の名前（色・状態・接続の状態・余白・字・角）。各値のすぐ上のコメントが説明                                          |
| `ui/styles/tokens.ts`                               | `tokens.css` の読み取り（Storybook とテストが使う）                                                                     |
| `ui/styles/Tokens.stories.tsx`                      | `tokens.css` の名前・値・説明を並べる                                                                                   |
| `ui/styles/tokens.test.ts`                          | 下の「テストが見張ること」                                                                                              |
| `ui/components/Button.tsx`・`button.css`            | ボタン                                                                                                                  |
| `ui/components/Card.tsx`・`card.css`                | Dialog の枠（`ModalCard`）と、カードの中の部分（`CardBody`・`CardTitle`・`CardText`・`CardError`・`CardActions`）       |
| `ui/components/Field.tsx`                           | 入力欄（`Field` がラベル、`Input` が 1 行の入力）                                                                       |
| `ui/components/ChoiceField.tsx`                     | 選択肢の欄（選択肢を横に並べ、各選択肢のキーを `Kbd` で出す。選択肢の数が変わる・多くなりうるものは `<select>` のまま） |
| `ui/components/InlineInput.tsx`・`inline-input.css` | その場の入力欄（一覧の行の名前を、その行の中で変える）                                                                  |
| `ui/components/Badge.tsx`・`badge.css`              | 札（行や見出しに添える短い印：種類・「出している」・「つながっていない」など）                                          |
| `ui/styles/focus.css`                               | キーボードで移ったフォーカスを示す線の既定（線を自分で決めていない押せるもの）                                          |
| `ui/components/KeyHints.tsx`・`key-hints.css`       | キー操作のヒント（`KeyHints`）と、キー 1 つ（`Kbd`）                                                                    |
| `ui/components/KeyFooter.tsx`                       | Dialog の Key footer（共通フッタ）の中身（知らせ・今効く操作の行）                                                      |
| `ui/components/webMenu.ts`                          | 右クリックで WebView のメニューを出さない（出すのは、入力欄と、選んである字の上だけ）                                   |

`theme.css` と `tokens.css` は、起動のとき `index.tsx` が読む（Storybook では `.storybook/preview.tsx`）。

## 共通の値

部品の CSS は、パレット（`--gh-*`）ではなく `tokens.css` の名前を使う。値を足すときは、すぐ上に説明のコメントを 1 つ書き、`== 見出し ==` のコメントの下に置く（Storybook はそのコメントを説明として出す）。

### 色

| 名前の頭        | 何に使うか                                                                                                           |
| --------------- | -------------------------------------------------------------------------------------------------------------------- |
| `--color-`      | 地（`bg`・`surface`・`field`）、字（`text`・`text-strong`・`text-muted`・`text-dim`）、縁、主の操作（`accent`）、幕  |
| `--shadow-`     | 後ろを触れたまま重ねるものの影                                                                                       |
| `--state-`      | 状態（下の「状態」）                                                                                                 |
| `--syntax-`     | コードの色付け（DB のタブの SQL の入力欄の予約語・文字列・数・コメント・型の名前、補完の候補の打った字と合った部分） |
| `--connection-` | 接続の状態（状態の丸）                                                                                               |

- Dialog の地（`--color-bg`）の上の本文は `--color-text`、カード（`--color-surface`）の中の字は `--color-text-strong`。
- 補いの字（ラベル・説明・状態の文）は `--color-text-muted`。さらに退かせるもの（未接続）だけ `--color-text-dim`。
- `--color-accent` は主の操作の地と、Focus frame にだけ使う。強調したいだけの字には使わない。
- マシンの色（`--machine-color`。`colors.ts` が決め、画面が style で入れる）は、どのマシンのものかを表す。状態の色としては使わない。

### 余白・角

- 余白は `--space-2`・`4`・`6`・`8`・`10`・`12`・`16`・`20`（数は px）から選ぶ。モックの寸法（px）とそのまま対応させるため、名前に数を入れた。
- 角の丸みは `--radius-4`（キーの印・札・メニューの項目）・`6`（ボタン・小さいアイコンのボタン）・`8`（入力欄・行・メニューや案内のように浮かべる小さい箱）・`12`（カード）。
- Dialog の一覧の行の高さは 40px（`.card-row`）。名前が等幅の一覧も同じ。
- ボタンの高さ（32px）・入力欄の高さ（40px）・Window の幅（560px）は、その部品の CSS に置く（ほかで使わないため）。

### Pane の並び

- Pane は、中で何が動いていても同じ枠（`base/panes/pane.css` の `.pane`）で、`--color-ground` の地の上に置く。縁は `--color-border` の 1px。2 つ以上並べている間、キーを向けている Pane に Focus frame（`--state-focus-ring`・`--state-focus-ring-width`）を引く。
- Pane どうしの間と、Pane と Window の端の間は、同じ広さ（`--pane-gap`）を空ける。元の値は 8px で、設定の `[gui.panes] gap`（0〜40）で変わる。起動のときに `index.tsx` が殻の命令 `pane_gap` で読み、`base/panes/gap.ts` が CSS の変数と、画面の計算で使う値の両方に入れる。
- 角の丸みは `--pane-radius`。`--radius-8` と `--pane-gap` の小さいほう（すき間が 0 なら丸めない。すき間が狭いのに角を丸めると、角に地の色の欠けが見えるため）。
- 内蔵ブラウザのページは OS の WebView で、角を丸められない。Pane の左右と下の縁から 4px（`overlay.ts` の `PAGE_INSET`）内側に置き、丸い角の外に出ないようにする。

### 字

- 画面の字は `--font-ui`（IBM Plex Sans JP。`fonts.ts` で同梱）。コマンド・パス・URL・長いエラー・ターミナルからコピーした字は `--font-mono`（ターミナルと同じ並び）。
- 大きさは役割で選ぶ：`--text-title`（Dialog の見出し）・`--text-input`（入力欄に打つ字）・`--text-body`（本文。画面の既定）・`--text-caption`（ラベル・補い・等幅）・`--text-label`（一覧の見出し・キーの印）。
- 太さは `--weight-regular`（本文）と `--weight-strong`（見出し・主ボタン・選んでいる行）の 2 つ。`fonts.ts` は 700 も読むが、Window の画面では使っていない。
- 折り返す本文の行の高さは `--leading-text`。

## 状態

状態は意味で決める。部品は、必要な状態だけを持つ（すべての状態を、どの部品にも足さない）。

| 状態       | 意味                                         | 今の見せ方（値）                                                                                                                  | 持つ部品（最初のセット）                                          |
| ---------- | -------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| 通常       | 押せる・読める                               | —                                                                                                                                 | ボタン                                                            |
| hover      | 押せるものの上にポインタがある               | 地を `--state-hover-bg` に（主ボタンは `--color-accent-hover`）。押せないときは変えない                                           | ボタン                                                            |
| フォーカス | キーの行き先                                 | キーボードで移ったときだけ（`:focus-visible`）枠 `--state-focus-ring`（太さ・間も `--state-focus-ring-*`）。入力欄は内側 1px の枠 | ボタン、Dialog の枠（focusSelf の Dialog そのものは枠を出さない） |
| 選択       | 一覧の中で、操作の対象として選んでいる       | Dialog の一覧の行：地 `--state-selected-bg`、枠 `--state-selected-outline`、太字                                                  | （後に回した Dialog の一覧の行）                                  |
| 無効       | 今は押せない                                 | 濃さ `--state-disabled-opacity`、ポインタは矢印                                                                                   | ボタン                                                            |
| 処理中     | 押したことを処理している。終わるまで押せない | 無効と同じ見た目に、`aria-busy`。字を「…しています」に変えるのは呼ぶ側                                                            | ボタン（`busy`）                                                  |
| 空         | 見せるものが無い                             | 一覧の代わりに `.card-empty` の文                                                                                                 | （後に回した Dialog の一覧）                                      |
| 成功       | 済んだ・できた                               | `--state-success`                                                                                                                 | —                                                                 |
| 警告       | 続けられるが気をつける                       | `--state-warning`                                                                                                                 | —                                                                 |
| 失敗       | できなかった・受け付けられなかった。壊す操作 | `--state-danger`。Dialog のエラーの文（`.card-error`）・断られた入力の枠と理由                                                    | —                                                                 |

同じ見た目に寄せてはいけない、別の意味のもの：

| 意味       | 表すもの                           | 値                                                                         |
| ---------- | ---------------------------------- | -------------------------------------------------------------------------- |
| 所属マシン | どのマシンのワークスペース・タブか | `--machine-color`（マシンごと）                                            |
| 接続の状態 | マシンにつながっているか           | `--connection-up`・`--connection-pending`・`--connection-down`（状態の丸） |
| フォーカス | キーの行き先                       | `--state-focus-ring`                                                       |
| 選択       | 操作の対象として選んでいる行       | `--state-selected-*`                                                       |

新しく作る所では、この 4 つを別の値で表す。キーの行き先の枠に、マシンの色や接続の状態の色を使わない。

## 部品

### ボタン（`Button`）

- **目的**：押して 1 つの操作をする。Dialog と右下の知らせの下の並び（`.card-actions`）に置く。
- **使う場面**：Dialog の「決める」、確認や許可の「はい・いいえ」、知らせの操作。Esc で閉じる Dialog の、閉じるだけ・やめるだけのボタンは置かない（「閉じ方」）。
- **使わない場面**：サイドバーの帯・タブの行の小さいボタン、ツリーや一覧の行（行そのものを押す）、サイドバーなどのアイコンだけのボタン、ブラウザのツールバー、URL を開くリンク。これらは今の見た目のまま、後で決める。
- **引数**：
  - `variant`：`"primary"`（主の操作）・`"danger"`（主の操作のうち、消す・終わらせる・捨てるもの。赤）・`"secondary"`（既定）。主ボタン（`primary` か `danger`）は 1 つの並びに 1 つまでで、右端に置く。確認や許可の「やめる」「許さない」は `secondary`。
  - `type`：既定は `"button"`。form の中で送るボタンだけ `"submit"`（入力欄の Enter で送れる。`AskpassDialog`）。
  - `disabled`：今は押せない。
  - `busy`：処理中。押せなくし、`aria-busy` を立てる。字を変えるときは呼ぶ側が children を変える（`UpdateBar` の「更新しています…」）。
  - `onClick`、`children`（字は翻訳の表から `T("…")` で引く）。
  - 押す代わりに打てるキーがあれば、字の前に `Kbd` で出す（`y`・`Cmd+Enter` など）。字の後ろの括弧には書かない。入力して送る Dialog の主ボタン（`Enter`）と「やめる」（`Esc`）には出さない。
- **状態**：通常・hover・フォーカス（focus-visible）・無効・処理中。
- **操作とフォーカス**：ふつうの `button` と同じ。Tab で移り、Enter・Space で押す。ボタンはキーを足さない（Dialog のキーは Dialog が受ける）。無効・処理中のボタンにはフォーカスが移らない。
- **組み合わせの例**：`components/Button` の `CancelAndPrimary`、下の「組み合わせの例」の Dialog。

### Dialog の枠（`ModalCard`）

- **目的**：真ん中に出して、閉じるまで後ろを触らせない Dialog の枠。
- **使う場面**：確かめる（閉じる・入れる・許す）、名前を入れる、一覧から選ぶ、キーの一覧。
- **使わない場面**：後ろを触れたまま出しておく知らせ（右下の `.card-notice`。`Notices.tsx`）、すぐ消えるトースト、リーダーの案内、ページ内検索のような帯。
- **引数**：
  - `label`：Dialog の名前（読み上げ）。見出しと同じ文にする。
  - `onCancel`：Esc（かな漢字変換の Esc は除く）と、`closeOnOutside` のときの外のクリックで呼ぶ。Dialog は自分では閉じない。閉じるのは、呼んだ側が出すのをやめたとき。
  - `width`：省くと 560px。キーの一覧・マシンの一覧は 640px、Workspace switcher は 880px。狭い画面では左右 16px をあけて縮む。
  - `focusSelf`：ユーザーの操作と関係なく開く Dialog（確認・ssh の質問・許可）。フォーカスを中のボタンではなく Dialog そのものに置き、打っていた Enter がボタンを押さないようにする。許すかを聞く Dialog は、さらに、出てから少しの間は許すボタンを押せなくする（`features/allowDelay.ts`）。
  - `closeOnOutside`：打ちかけの入力が無い Dialog（選ぶ・一覧を操作する・見るだけ）はどれも付け、外のクリックで閉じる。答えや入力を送る Dialog は付けない。中で入力欄を開いている間だけ止めるなら `false` を渡す。
  - `header`・`footer`・`status`：上と下に固定する段（下の「段」）。JSX をそのまま渡す。
- **段**：`header`（見出し。ふつうは `CardTitle`）・中身（`children`）・`status`（できなかった理由と今の状態の文。省ける）・`footer`（ふつうは `CardActions`。キーの案内も置ける）。見出し・`status`・`footer` は動かず、Dialog の高さに収まらないときは中身だけがスクロールする。できなかった理由（`CardError`）と状態の文（`role="status"` の `CardText`）は、中身の一番下に置かず `status` に渡す（中身がスクロールしても見えたままにする。#524）。段の境目には、カードの縁と同じ色（`--color-border`）の 1px の線を、いつも引く。`footer` は省ける。`header` を省けるのは、中身が自分で見出しを描く Dialog（履歴の一覧 `HistoryPanel`）だけ。
- **高さ**：Dialog の高さは `card.css` の `.card-modal` と `.card-content` だけで決める。Dialog は中身の高さ（`fit-content`）で、画面に収まらない（`max-height` を超える）ときは中身の段だけが縮んでスクロールする。中身の段の子（本文の塊など）は縮まないが、中身の直下の一覧（`.card-rows`）だけは縮み、一覧が Dialog の高さを使い切るときは一覧の中だけがスクロールする（中身が二重にスクロールしない）。Dialog ごとの CSS に、高さの決め方（`flex`・`min-height: 0` での縮め方）を書かない。高さを固定するのは Workspace switcher（`switcher.css`）だけ（#524）。
- **段の中身**：中身は `CardBody`（本文 `CardText`・入力欄 `Field`・理由 `CardError`）や一覧。`CardActions` は `Button` を右寄せにし、主ボタンが右端。狭いとボタンは折り返す。Dialog の中で `.card-body` などの class を手で書かない。右下の知らせも同じ部分を使う（見出しは `CardTitle level={2}`）。
- **送るボタン**：form の送るボタンは `footer`（form の外）に置くので、`Button` の `form` に form の id を渡す（`AskpassDialog`）。
- **閉じ方**：Esc で閉じる Dialog には、閉じるだけの「閉じる」「やめる」ボタンも右上の ✕ も置かない（閉じ方は、どの Dialog でも `Esc`。Key footer には出さない。まだ前の決まりの Dialog（クリップボードの履歴・DB の履歴）は、Key footer に `Esc` を出す）。ボタンを置くのは、決める・許す・送る操作と、それとやめるを選ぶ確認の Dialog（`CardActions`）だけ。キーで一覧を動かす Dialog は、`footer` に `KeyFooter` を置く（下の「共通フッタ」）。
- **操作とフォーカス**：開くと中の最初の押せるもの（`focusSelf` なら Dialog そのもの）にフォーカスが移る。Esc で `onCancel`（macOS の全画面が解けないよう、Esc の既定の動きは止める）。閉じると、開く前にフォーカスがあった所へ戻す（その間にキーを向ける Pane が替わっていたら、今の Pane に向ける。[panes.md](panes.md) の「枠とキーの行き先をそろえる」）。決める（Enter）は Dialog ごとに決める（入力欄の Enter で決める Dialog は、入力欄が `isComposingKey` で変換の Enter を除く）。
- **組み合わせの例**：下の表。

### 確かめる問い（`ConfirmInline`・`ConfirmCard`）

- **目的**：消す・閉じる・許すなどの前に確かめる。どちらでも答えるキーは同じ（`y`・`n`・`Esc`、許可の 3 つ目は `a`。`Enter` では何も起きない。`ui/components/confirmKey.ts`）。
- **使い分け**：一覧の行への操作は `ConfirmInline`（その行の右に、問い・`y`・`n` を出す）。行の無い操作と、プログラムからの頼みは `ConfirmCard`（Dialog）。決まりの全部は [ui-ux-review.md](ui-ux-review.md) の 4.4 と 4.5。
- **`ConfirmInline`**：行の要素に `data-confirming` を付けると、行の地と枠が壊す操作の色になる（`confirm.css`）。キーは、行を持つ一覧が `takeConfirmKey` で受ける。確かめている間の Key footer は `confirmFooter`（`ui/modules/commands/confirmFooter.ts`）。別の行を押したら、問いをやめてその行を選ぶ。消すと一緒に起きることは、Key footer の `note` に `.confirm-note` の文で添える。
- **`ConfirmBelow`**：幅の狭い行（サイドバーの帯・タブの行）で、行のすぐ下に、失うものの文と問いを出す。キーを受ける一覧が無い所では `takeFocus` を付けると、フォーカスを取って自分で `y`・`n`・`Esc` を受け、フォーカスがほかへ移ったら聞くのをやめる。
- **`ConfirmCard`**：フォーカスは Dialog そのものに置く。`yes`・`no`・`always` はボタンの字。`danger` は、消す・終わらせる・捨てる操作（ボタンが赤い）。`asked` は、プログラムの頼みなど、ユーザーの操作と関係なく開くとき（打つ手が止まるまで `y` と `a` を受けない）。`canAllow` は、出てから少しの間、許すボタンを押せなくする（`features/allowDelay.ts`）。
- **組み合わせの例**：`modules/closing/CloseCard`・`main-window/mic/MicDialog`（`ConfirmCard`）、`main-window/workspace-context/WorkspaceContextDialog` の `ConfirmRemove`・`main-window/db/DbConnectionPicker` の `Removing`（`ConfirmInline`）、`main-window/sidebar/CloseAsk`（`ConfirmBelow`）。

### 共通フッタ（`KeyFooter`）

- **目的**：Dialog の Key footer に、その Dialog で今効く操作を全部、何に効くかの見出し付きの行で出す。キーを覚えなくても、`?` を開かなくても、次に何ができるかが分かるようにする（#487）。決まりの全部は [ui-ux-review.md](ui-ux-review.md) の 4.7。
- **使う場面**：キーで一覧を動かす Dialog（マシンのダイアログ・Workspace switcher・タブの Dialog・一覧から選ぶ Dialog・ブックマークの一覧）。`ModalCard` の `footer` に渡す。
- **使わない場面**：確かめる Dialog（`ConfirmCard`）と、入力して送る Dialog（DB の権限を強める Dialog など。ボタンが案内を兼ねる。`CardActions` だけを置く）。ペイン（動画・画像。Key footer が無いので `?` だけ）。
- **出すもの**：
  - 今効く操作だけ。効かない操作は出さない。選んでいる行・効いている列・Dialog の状態が変わると、中身が変わる。
  - 何に効くかで行を分け、行の頭に見出し（`title`）を置く。見出しは説明の文（日本語の Dialog では日本語、英語の Dialog では英語）。操作の名前は、どちらの言語でも英語。
  - どの Dialog でも同じ意味のキー（`Enter`・`Esc`・`h` `j` `k` `l`・矢印・`?`。`placeKeys.ts` の `COMMON_KEYS`）は出さない。意味が変わる間だけ出す。
  - `?` の一覧への案内は出さない。
  - Key footer はいつも出す。操作が無い行も、見出しは出す。
  - Key footer に押せるボタンは出さない（枠の付いたボタンにしない）。選ぶ間の選択肢（作るタブの種類）は、Key footer ではなく、操作の場所のすぐ近くのメニュー（`PopupMenu`）に出し、Key footer には、そのキーを 1 つの項目（`t` `b` `B` `d` choose kind）にまとめて出す。
- **引数**：
  - `rows`：今効く操作の行（`placeKeys.ts` の `FooterRow`）。Dialog ごとのキーのファイル（`dbWindowKey.ts` の `dbWindowFooter`・`switcherKey.ts` の `switcherFooter`・`terminalWindowKey.ts` の `terminalWindowFooter`・`browserWindowKey.ts` の `browserWindowFooter`・`machineFooter.ts` の `machineDialogFooter`・`bookmarkFooter.ts` の `bookmarkDialogFooter`・`apps/db/features/pickerKeys.ts` の `dbPickerFooter`）が、Dialog の状態から作る。選ぶだけの小さな Dialog は、`pickOnlyRows(見出し)` で見出しだけの 1 行にする。ふだんの操作の項目は `placeItem(場所, キー, 名前)` で `?` の一覧の表の行から引くので、Key footer・`?` の一覧・判定のキーがずれない。
  - `items`：まだ行の形にしていない Dialog（クリップボードの履歴・DB の履歴）の基本操作のヒント（`basicHints`）。使う Dialog が無くなったら消す。
  - `note`：行の上に出す知らせ（操作できない理由など。`role` を付けた `CardText`）。
- **`?` の一覧**：Dialog のキーの全部の表（今効かない操作・どの Dialog でも同じキー・別のキーを含む）。`placeKeys.ts` の表（`placeKeys()`。使うときに今の言語で作る）に書き、Dialog のキーの判定が `?` を受けて `openKeyList(場所)` を呼ぶ。Dialog の場所（`isWindowPlace`）は、その Dialog のキーだけを出す。閉じると、下の Dialog の、`?` を押す前にフォーカスがあった所へ戻る（`ModalCard` が戻す）。
- **Dialog の枠を自分で持つ中身**（履歴の一覧 `HistoryPanel`。外から開く小さな Window にも出る）は、`CardFooter` の中に `KeyHints` を自分で置く（「コピーしました」の知らせの入れ物と一緒に）。
- **組み合わせの例**：`main-window/workspaces/WorkspaceSwitcher`（行。列と状態で替わる。作るタブの種類はボタン）、`main-window/tab-window/DbWindow`・`BrowserWindow`・`TerminalWindow`（知らせと 2 行。ターミナルのタブの Dialog は、分ける向きを待つ間だけ別の 1 行）、`main-window/sessions/MachineDialog`（知らせと 2 行。名前を打つ間は見出しだけ）、`main-window/content/browser/BookmarkDialog`（1 行）、選ぶだけの小さな Dialog（`MachinePicker`・`TabMovePicker`・`WorkspaceKindPicker`・`MascotDialog`・`DbConnectionPicker`・`DbExportDialog`。見出しだけの 1 行）。

## 組み合わせの例

どれもアプリの Window そのもの（見本だけの作り直しではない）。Storybook では、外への頼みだけを偽物にして出す。

| Dialog                                                                         | 組み合わせ                                                                                                                                                                                                | Storybook                                  |
| ------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------ |
| ワークスペースを閉じる確認（`modules/closing/CloseCard.tsx`）                  | `ConfirmCard`・見出しと本文・やめると赤い主ボタン                                                                                                                                                         | `modules/closing/CloseCard`                |
| kisui を入れるかの確認（`main-window/sessions/InstallCard.tsx`）               | `ConfirmCard`・本文・前に失敗した理由・ボタン                                                                                                                                                             | `main-window/sessions/InstallCard`         |
| ファイルの転送を許すかの確認（`main-window/file-transfer/TransferDialog.tsx`） | `ConfirmCard`・本文・許すと読まれるものの一覧（`.transfer-list`。項目を省かず、多いときは一覧の中だけがスクロールする。Tab で一覧にフォーカスを移すと、ブラウザのふつうのキーで動く）・許さないと主ボタン | `main-window/file-transfer/TransferDialog` |
| 新しい版の知らせ（`main-window/notifications/UpdateBar.tsx`）                  | 右下の知らせ・本文・失敗の理由・処理中の主ボタン                                                                                                                                                          | `main-window/notifications/UpdateBar`      |

## #306 との対応

#306（画面全体の点検と統一の方針）の項目と、ここでの扱い。#306 の本文は変えていない。点検の結果と、未確定の項目の案は [ui-ux-review.md](ui-ux-review.md)。

| #306 の項目                        | #306 での状態            | ここでの扱い                                                                                                                                                         |
| ---------------------------------- | ------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 基本操作は共通フッタ、詳しくは `?` | 合意済み                 | #306 で実装した。#487 で、今効く操作を全部共通フッタに出す決まりに変えた（上の「共通フッタ」）。`KeyFooter` にボタンの並びは置かない（閉じるだけのボタンは置かない） |
| 同じ入力エラーの色（黄と赤）       | 決めた                   | 受け付けられなかった・できなかったは、どこでも失敗の色（`--state-danger`）                                                                                           |
| 同じワークスペースを閉じる手順     | 未合意                   | どの入口でも同じ条件で 1 回だけ聞く形にそろえた（ui-ux-review.md の 3.3 と 4.5）                                                                                     |
| フォーカス・選択・状態の意味       | 決めた                   | 4 つの意味（所属マシン・接続の状態・フォーカス・選択）を別の値で表す。キーの行き先の枠は、サイドバーもエディタも `--state-focus-ring`                                |
| Pane border のつかみ方と反応       | 未確定                   | 扱わない（#303）                                                                                                                                                     |
| 入力に失敗したときの説明           | 決めた                   | 入力欄のすぐ下に、理由を文で出す                                                                                                                                     |
| 同じ行操作・利用不能操作の伝え方   | 未確定                   | ボタンの「無効」と「処理中」の見せ方だけ決めた（今の Dialog のボタンと同じ）。隠すか、理由を出すかの決まりは未確定（サイドバーは隠す）                               |
| 同じ名前変更操作のキー             | 決めた                   | 名前を変えるのは、どの Dialog でも `r`。マシンのダイアログの「つなぎ直す」は `c`                                                                                     |
| ヒントと詳細ヘルプ                 | 合意済み（フッタと `?`） | ヒントの見た目を `KeyHints` に、Dialog の Key footer を `KeyFooter` にそろえた。文のまま残るヒントは ui-ux-review.md の案 G                                          |

## テストが見張ること

| テスト                                                                                                                                                                                    | 見張ること                                                                                                                                                                                                                                                  |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ui/gui/src/ui/styles/tokens.test.ts`                                                                                                                                                     | `tokens.css` のどの値にも説明と見出しがあり、名前が重ならず、読む名前がある。`card.css`・`button.css` が色を直に書かず、パレットを直に読まず、無い名前を読まない                                                                                            |
| `ui/gui/src/ui/components/cardHeight.test.ts`                                                                                                                                             | Dialog の高さの決め方（上の「Dialog の枠」の「高さ」）。中身の段の `flex-basis` が `auto` で、Dialog の高さを書き替える CSS が Workspace switcher のほかに無い。`status` の段が動かず、できなかった理由（`CardError`）を `status` に渡している              |
| `ui/gui/src/ui/main-window/cssOrder.test.ts`                                                                                                                                              | メインウィンドウの CSS の並び（`button.css` を足した）                                                                                                                                                                                                      |
| `ui/gui/src/features/commands/placeKeys.test.ts`・`ui/gui/src/ui/main-window/workspaces/switcherKey.test.ts`・`apps/db/ui/dbWindowKey.test.ts`・`apps/db/features/connectionForm.test.ts` | 共通フッタの中身（`switcherFooter`・`dbWindowFooter`・`dbPickerFooter`。前の決まりの Dialog は `basicHints`）。Key footer に出す項目と `?` の一覧の表のキーを、その状態の Dialog のキーの判定が受けること。表の操作が、どこかの状態で Key footer に出ること |
