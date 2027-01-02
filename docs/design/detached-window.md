# Detached Window：タブを別の Window に出す

複数のモニターで、片方に Browser tab、もう片方に Terminal tab を出して作業できるように、タブを 1 つ、別の OS の Window に移して表示する。その設計（#606）。

- 最初に開いた Window が **Main Window**。Tab を 1 つだけ表示する別の Window（並べた Pane は全部出す）が **Detached Window**（用語は [glossary.md](../glossary.md)）。
- ペインの Dialog・App の Dialog（コードは `tab_window.tsx`）とは別のもの。取り違えないよう、Detached Window のコードの名前には `detached` を使う。

## 今あるもの（土台）と、これから足すもの

今あるのは土台と、Browser tab と Terminal tab と Database tab を移す native 側の命令と、それを利用者に出す操作（#614。下の「利用者に見える操作」）。

| もの                                                                       | 今                                                                                                                                                                                                                    |
| -------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Detached Window を作る・閉じる・前に出す native 側の命令                   | ある（`detached_window.rs`）                                                                                                                                                                                          |
| 命令を呼んだ画面の検査（Main Window だけ／Main Window と Detached Window） | ある（`caller.rs`）                                                                                                                                                                                                   |
| Detached Window の画面                                                     | Main Window の画面が渡す並びのとおりに、ターミナル・内蔵ブラウザのページ・DB の Pane を、Main Window と同じ土台（`app/desktop/src/panes/`）で並べる。タブを持たなければ空（`app/desktop/src/views/detached_window/page.tsx`） |
| Main Window を閉じたら Detached Window も全部閉じる                        | ある                                                                                                                                                                                                                  |
| Browser tab を移す・戻す                                                   | ある（native 側の命令 `browser_detach`・`browser_attach`。下の「Browser tab を移す」。#608）                                                                                                                          |
| Terminal tab を移す・戻す                                                  | ある（native 側の命令 `term_detach`・`term_attach`。`kisui serve` とは Main Window の画面が中継し、Detached Window がペインを描く。下の「Terminal tab を移す」。#609）                                                |
| Database tab を移す・戻す                                                  | ある（native 側の命令 `db_detach`・`db_attach`。状態は Main Window の画面が持ち、Detached Window の画面は描いて操作を渡す。下の「Database tab を移す」。#611）                                                        |
| 利用者に見える操作とキー                                                   | ある（リーダーの `d`、Detached Window のリーダー。下の「利用者に見える操作」。#614）                                                                                                                                  |
| 種類の違う Pane を並べた Tab を移す・戻す                                  | ある（並べた中身を全部、1 つの Window が持つ。下の「種類の違う Pane を並べた Tab を移す」。#753）                                                                                                                     |
| 位置と大きさを覚えて、次の起動で開き直す                                   | ある（`detached_place.rs`・`features/workspaces/restore_detached.ts`。下の「保存の形」。#616）                                                                                                                         |

これから足すものの、利用者から見た動き：

- 1 つの操作で、Main Window のタブを Detached Window へ、Detached Window のタブを Main Window へ移す（同じ操作で行き来する）。同じタブを 2 つの Window に同時には出さない。
- タブが Detached Window にある間、Main Window のタブの一覧にはそのタブを印付きで出し、選ぶと Detached Window が前に出る。
- Detached Window でワークスペースやタブを切り替える操作をすると、Main Window が前に出て、そこで切り替わる。
- Detached Window を閉じると、そのタブも閉じる。Main Window を閉じると、Detached Window も全部閉じる。

## 状態の持ち主

**ワークスペースとタブの状態の持ち主は、Main Window の画面 1 つ。** Detached Window の画面は状態を書かない。

- 画面の記録（webview の localStorage）は、同じ origin の画面で共有される。2 つの画面が同じキーを読んで書くと、片方の書いたものをもう片方が古い中身で上書きする。だから書くのは Main Window の画面だけにする。
- `app/desktop/src/index.tsx` は、Detached Window の画面に記録の受け口（`KeyValueStore`）を渡さない。`oxlint.config.ts` の規則が、`views/detached_window/` が `localStorage` などに触らないことを見張る。
- どのタブがどの Detached Window にあるかは、native 側が覚える（`detached_window.rs` の `DetachedWindows`。ラベル → 今持っているタブ）。Detached Window の画面からの命令を「その Window が今持っているタブのものだけ」に絞るのと、ページからのキーを届ける先を決めるのに要る。Main Window の画面は、native 側の知らせ（Browser tab は `browser-detached`）で、タブが Detached Window にあるかを知る。ラベルは起動している間だけのもので、記録には書かない。次の起動で開き直すために、タブと Window の位置と大きさは別に書く（下の「保存の形」）。

**`kisui serve` への接続も、Main Window の画面が持つ。** `kisui serve` が受け付ける GUI は 1 つだけなので（[gui-protocol.md](gui-protocol.md) の「1 つの GUI だけ」）、Detached Window の画面は自分ではつながない。native 側の `connect`・`send`・`disconnect` は Main Window の画面だけが呼べる。

**人に聞く Dialog や知らせを受けて処理するのも、Main Window の画面だけ。** ssh の質問（`askpass`）・OS の通知の答え（`notify-response`）・「閉じる」の頼み（`close-request`）などを両方の画面が処理すると、二重になる。

## 中継の形

Detached Window の画面が要るもの（ターミナルの出力、タブの状態）は、Main Window の画面が渡す。Detached Window の画面でしたこと（キーの入力、タブを戻す頼み）は、Main Window の画面が受けて行う。どちらも native 側を通す。

```text
Detached Window の画面 ──命令──▶ native 側（呼んだ画面のラベルを確かめ、ラベルを付ける）──知らせ──▶ Main Window の画面
Detached Window の画面 ◀──知らせ── native 側（宛先のラベルを確かめる）◀──命令── Main Window の画面
```

- **画面どうしで直に知らせを送り合わない。** Detached Window の画面には、知らせを送る権限（`core:event:allow-emit`）を渡していない。渡すと、Detached Window の画面が Main Window の画面の受ける知らせ（`askpass` など）を偽って送れる。
- Detached Window → Main Window：Detached Window の画面が native 側の命令を呼ぶ。native 側は呼んだ webview が自分の作った Detached Window かを確かめ（`from_app_screen`）、そのラベルを付けて Main Window の画面に知らせる。どの Window から来たかは、画面の言い分ではなく native 側が付けたラベルで分かる。
- Main Window → Detached Window：Main Window の画面が native 側の命令を呼び（`from_main`）、native 側が宛先のラベルを確かめてから、その Window の画面にだけ知らせる。
- この向きの命令と知らせは、タブの種類ごとに、要る分だけ足す。今あるのは、Detached Window が閉じたことを Main Window の画面に知らせる `detached-window-closed`（中身は閉じた Window のラベル）と、Browser tab のもの（下の「Browser tab を移す」）と、Terminal tab のもの（下の「Terminal tab を移す」）と、Database tab のもの（下の「Database tab を移す」）。

知らせの受け方の決まり：

- tauri の `listen`（`@tauri-apps/api/event`）は、宛先を決めて送った知らせ（`emit_to`）も、全部の画面に送った知らせ（`emit`）も受け取る。宛先を絞るのは受ける側の指定で、送る側の `emit_to` だけでは絞れない。
- だから Detached Window の画面は、自分の Window 宛ての知らせだけを、自分のラベルを宛先に指定した listen で受ける。知らせの名前は `detached-window-` で始め、Main Window の画面が受ける知らせ（`shj-line`・`askpass`・`close-request`・`browser-…` など）と同じ名前を使わない。
- native 側が全部の画面に送っている知らせ（`connection.rs` の `shj-line` など）は Detached Window の画面にも届くが、Detached Window の画面はそれを聞かない。

## 命令の検査

native 側の命令（`#[tauri::command]`）は、呼んだ webview を必ず確かめる（`app/desktop/native/src/caller.rs`）。

| 検査              | 通す画面                       | 使う命令                                                                                                                                                                                                                                                                                                                                                                  |
| ----------------- | ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `from_main`       | Main Window                    | 既定。Detached Window を作る・閉じる・前に出す命令、`connect`・`send`・`disconnect`、タブを移す・戻す命令、Detached Window の画面に Terminal tab の出力を渡す `detached_term_deliver`・Database tab の状態を渡す `detached_db_deliver`・Tab の並びを渡す `detached_tab_deliver`、Main Window を前に出す `main_window_focus`、ブックマーク、クリップボードの履歴、更新など |
| `from_app_screen` | Main Window と Detached Window | Detached Window で要る命令だけ。今は `ui_language`（画面の言葉。起動のときに読む）                                                                                                                                                                                                                                                                                        |
| `from_detached`   | Detached Window                | その Window が今持っているタブについての命令。今は `detached_browser_bounds`・`detached_browser_focus`（#608）・`detached_browser_hide`（#753）と `detached_tab_send`（#753）と `detached_term_send`（#609）と `detached_db_send`（#611）と `detached_request`（#614）と `detached_browser_layer`（#614）と `detached_window_ready`（#616）                               |
| `from_popup`      | クリップボードの履歴の Window  | 履歴の Window の命令                                                                                                                                                                                                                                                                                                                                                      |

- Detached Window かどうかは、ラベルの形ではなく、native 側が作って覚えているラベルの集合（`DetachedWindows`）で確かめる。
- ラベルは native 側が作る（`detached-<番号>`。番号は使い回さない）。画面から受け取った文字をラベルにしない。内蔵ブラウザのタブ（子の webview。`browser-…`）と同じ始まりにしない。
- Browser tab を Detached Window に置くと、タブのページ（子の webview）は Detached Window の中に移る。その webview のラベルは `browser-…` のままで集合に無いので、そこからの命令はどの検査も通らない。
- 命令を足したら `from_main` にする。Detached Window で要るものだけを `from_app_screen` に広げ、`caller.rs` のテスト `every_command_checks_its_caller` の表に足す（表に無い命令が `from_app_screen` を使うと、テストが落ちる）。
- Detached Window の画面が、自分の Window のタブを動かす命令は `from_detached` にする。`from_detached` は呼んだ Window のラベルを返すので、命令は、画面が指したタブを、そのラベルの Window が今持っているときだけ通す（`DetachedWindows::holds`）。ほかの Window のタブは指せない。

tauri の権限（`app/desktop/src-tauri/capabilities/`）：

- Detached Window の画面の権限は `detached-window.json`。`webviews` で指す（`windows` では指さない。`windows` で指すと、その Window に置いた Browser tab のページにも権限が当たる）。
- ラベルは作るたびに変わるので、`detached-*` のワイルドカードで指す。`browser-` で始まるラベルには当たらない。`open_url.rs` のテスト `no_capability_for_remote_pages` が、capability の指し方がこの形だけであること、タブのページに当たらないことを見張る。
- 渡すのは知らせの listen だけ。クリップボードなどは、要るタブの種類を足すときに、要る分だけ足す。

`kisui` コマンドからは Detached Window を開けない・タブを移せない。Pane の中のプログラムが Window を増やせないようにするため、`window.run` の受け持ち（`app/desktop/src/features/` の `…-commands.ts`）には足さない（`tools/checks/window/detached_window.ts` が見張る）。

## 利用者に見える操作（#614）

- **移す・戻す**：リーダーの `d`（コマンド `tab.detach`）。Main Window にあるタブは移し、Detached Window にあるタブは戻す。`p` の Dialog の `d` も同じ。つながっていないマシンのターミナル・DB のタブと、ページがまだ無いブラウザのタブは移さない（理由を Notice に出す）。`kisui` コマンドと Pane の中のプログラムからは、移せない・戻せない。
- **タブの一覧の印**：サイドバーと Workspace switcher のタブの行に「Detached」の印（`.tab-detached`）。種類の違う Pane を並べた Tab の行には、中身が 1 つでも Detached Window にあれば付ける。
- **選ぶと前に出る**：Main Window で、Detached Window にあるタブを選ぶと（行を押す・順に回る・`kisui tab show` など、どの道でも。同じタブをもう一度押したときも）、その Window を前に出す。`kisui tab show` など Pane の中から来る道は、今までの `keysMayMove` の確かめを通ったときだけ動くので、Window を前に出すのも同じ確かめの内側（Pane の中のプログラムが、許されていないのに Window を動かすことはない）。
- **Detached Window のリーダー**：Main Window と同じキーで入る。`w` `t` は Main Window を前に出して Workspace switcher を開き、`n` は Main Window を前に出して空のタブを作り、`p` はペインの Dialog（Main Window と同じ部品を、この Window の中に開く）、`d` は戻す。ペインを移る・入れ替える・リサイズモードに入る操作は、この Dialog の中のキーでする。案内は Window の下の 1 行。リサイズモードの案内も、同じ所に出す。内蔵ブラウザのページの上では、macOS は、ページを縮めずに、画面をページより前に出して案内を重ねる（native 側の `detached_browser_layer`。`from_detached`。引数は重ねるかどうかの真偽値だけで、相手のページは呼んだ Window が持つもの）。重ねる仕組みが無い OS は、Main Window の今の扱いに合わせ、ページの下の端を案内の行の分だけ上げる。リーダーを通さない Shortcut のうち、ペインを分ける・閉じる・隠す・リサイズモードは、その Window のターミナルが受ける。
- **Detached Window の画面から Main Window への頼み**：native 側の `detached_request`（`from_detached`）。頼めるのは、決めた 4 つ（`attach` `workspace` `tab` `newTab`）だけで、引数を持たない。どのタブかは、頼んだ Window が今持っているタブで決まる（画面からタブの id を受け取らない）。native 側が頼んだ Window のラベルを付けて Main Window の画面に `detached-request` を送り、Main Window を前に出す。capability（`detached-window.json`）は広げていない。
- **前に出すのは、出しているタブが替わったとき全般**：Detached Window を前に出すのは、人がタブを選んだときに限らない。出しているタブが、Detached Window にあるタブに替わったときは、替わった道（行を押す・`kisui tab show`・出していたタブが閉じて次のタブに移った、など）によらず前に出す。出しているタブが替わること自体は、今までも、閉じたあとに次のタブへキーが移る動きとして起きていて、前に出すのは、その結果の見える所を見せるだけにした。Window を動かす新しい口は増やしていない（Pane の中のプログラムからは、`keysMayMove` を通る `kisui tab show` などで出しているタブが替わったときだけ前に出る。タブの移す・戻すは、これまでどおりできない）。人がほかのアプリで作業している間に前に出る場合があるのは、分かった上で受け入れた（出しているタブが替わった Window を見せないほうが、迷子になりやすい）。
- **Detached Window を閉じる**：そのタブも閉じる。Main Window を閉じると、Detached Window も全部閉じる（土台）。
- **Main Window のペインにキーを向けたとき**：出しているタブが Detached Window にあれば、Main Window のペインには案内しか無く、打った字が消えるので、その Window を前に出してキーを渡す。案内を押したとき、Workspace switcher で今のワークスペースを選び直したとき、Workspace switcher を Esc などで選ばずに閉じてキーがペインに戻ったとき（Detached Window の `w` `t` で開いたときは、元の Window に戻ることになる）。サイドバー・URL バー・リーダーは、Main Window で使える。
- **Main Window のペインの操作**：選んでいるのが Detached Window にあるターミナルのタブのとき、`pane.*`（Cmd+W・Cmd+D・リサイズモードなど）と `p` のペインの Dialog は、Main Window の（見えていない）ペインには何もせず、その Window を前に出す。転送はしない（どのペインを閉じるかの判断を、見ている Window に任せる）。ブラウザと DB の Dialog（`a`）は、状態を Main Window が持つので、移していても開く。

## Window の動き

- 作る：`detached_window_open`（Main Window の画面だけ）。作った Window のラベルを返す。中身は Main Window と同じ `index.html` で、画面はラベルを見て Detached Window の画面を出す（`app/desktop/src/index.tsx`）。見えない状態で作り、画面の読み込みが終わってから見せる（白く光らないように。#594）。
- 閉じる：`detached_window_close`（Main Window の画面だけ）。利用者が Window の閉じるボタンで閉じたときも含めて、閉じたら native 側がラベルを忘れ、`detached-window-closed` を Main Window の画面に知らせる。タブを持ったまま閉じたら、そのタブも閉じる。
- Window を探すのは `get_window`。tauri の `get_webview_window`・`webview_windows` は、webview が 1 つだけの Window しか返さないので、Browser tab のページ（子の webview）を置いた Window を見つけられない。
- 前に出す：`detached_window_focus`（Main Window の画面だけ）。
- 出てすぐに、キーが効く（macOS）：キーの行き先は、いつも画面かページの webview にする（`first_responder.rs`。Main Window も同じ）。tao は、Window を初めて見せたときと、フルスクリーンを出たときに、キーを画面にもページにも渡さない自分の view に、行き先を移すため。画面は、キーが来たら（`window` の `focus`）、キーを向けている Pane に向け直す。向ける先がページのときは、少し待ってから向ける（`screen_focus.ts`）。ページにキーがあるときにターミナルを押すと、押したことより先に画面にキーが来るので、すぐに向けると、押した所からキーをページに取り返してしまうため。画面が動き出す前にキーが来ていることもあるので、並びが届いたときにも向ける。並びが届いた直後は、Pane をまだ描いていないので、向けられるまで 1 フレームごとに試す（`page.tsx` の `focusWhenShown`）。
- 閉じた Window の本体（macOS の NSWindow）は、閉じた知らせを片付け終えたら手放す（`closed_window.rs`）。tao は、0.37.1 まで本体を手放さず、閉じるたびに見えない Window が 1 つ残っていた。0.37.2 で直ったが、閉じた知らせが届く前に本体が無くなると、続けて作った Window が閉じたことにされることがある（tauri の #16717）ので、知らせを片付けるまでは持つ。
- Main Window が閉じたら、native 側が Detached Window を全部閉じる（残るとアプリが終わらない）。
- macOS の Cmd+W（メニューの「Close」）：Detached Window にフォーカスがあるときは、Window を丸ごと閉じない。Main Window の画面にも送らない（送ると、見えていない Main Window のペインが閉じる）。何を閉じるかは、移すタブの種類ごとに決める。Terminal tab を置いた Detached Window では、その Window の画面が、キーを向けているペインを閉じる（下の「Terminal tab を移す」）。ほかは、今は何もしない（Database tab を置いた Detached Window でも）。Browser tab を置いた Detached Window でも、何もしない（Main Window で Browser tab を出している間の Cmd+W が、何も閉じないのと同じ）。

利用者に見える操作は、下の「利用者に見える操作」。命令を直に呼んで確かめるときは、開発のときだけ、Main Window の DevTools（debug のビルド）から呼ぶ。

```js
const label = await window.__TAURI_INTERNALS__.invoke("detached_window_open");
await window.__TAURI_INTERNALS__.invoke("detached_window_focus", { label });
await window.__TAURI_INTERNALS__.invoke("detached_window_close", { label });
```

## Browser tab を移す

Browser tab のページ（子の webview。`browser.rs`）を、Main Window から Detached Window へ移し、また戻す（#608）。移動であって複製ではない：同じページを 2 つの Window に出さない（ページを 2 回読み込まない。音が 2 つ鳴らない）。

- **ページは作り直さない。** 子の webview をそのまま移す（tauri の `Webview::reparent`）。ログインもスクロールの位置も残り、読み込み直さない。
- **移す**：`browser_detach`（Main Window の画面だけ。引数はタブの id）。native 側が Detached Window を 1 つ作り、その Window にタブを持たせ、ページを移して隠す。作った Window のラベルを返す。ページがまだ無いタブ（一度も出していないタブ・新しいタブのページ）と、もう Detached Window にあるタブは断る。
- **戻す**：`browser_attach`（Main Window の画面だけ）。native 側がページを Main Window に移して隠し、タブを手放させてから Detached Window を閉じる。
- **Main Window の画面への知らせ**：どちらのあとも、native 側が `browser-detached`（`tab` と、持っている Detached Window の `label`。Main Window に戻ったら `null`）を送る。画面はタブに「Detached Window にある」と書く（`BrowserTab.detached`。記録には書かない）。ある間、ページを出す場所（`pageViews`）は、そのタブのページを置かない・見せない・隠さない・前に出さない・キーを向けない（タブを選ぶと、「Detached Window に出している」という文を出す）。戻ってきたページは、出しているタブなら、置き直して見せる。
- **native 側も断る**：Detached Window にあるタブについて、Main Window の画面からの `browser_bounds`・`browser_visible`・`browser_layer`・`browser_focus` は断る。画面は知らせでタブが移ったことを知るので、行き違いの頼みが届くことがある（`browser_layer` は Main Window への `reparent` なので、通すとページが戻ってしまう）。URL を開く・戻る・進む・読み込み直す・止める・表示の大きさ・ページ内検索・DevTools・閉じるは、タブが Detached Window にあっても Main Window の画面から働く（状態の持ち主は Main Window の画面）。
- **Detached Window の画面**は、ページを出す四角（ページだけの Window では画面いっぱい。並べているときは、その Pane の中）を測って `detached_browser_bounds` で native 側に渡し（native 側は置いて見せる）、`detached_browser_focus` でキーをページに向ける。隠すのは `detached_browser_hide`（1 つの Pane だけを出している間・Dialog の間）。ページの上に重なるものは、Main Window と同じ決まり（`pane-apps/browser/ui/views/overlay.ts`）で、画面から探す（`pane-apps/browser/ui/views/detached/pages.ts`）。`<dialog>` が開いていれば、どの Dialog でもページを隠す。浮かべるもの（`data-overlay`。リーダーの案内・右クリックのメニュー・下に出す知らせ）が重なれば、macOS は画面を前に出し、ほかの OS はページの下の端を上げる。Dialog やメニューを足すときに、ページを隠すための受け渡しは要らない。どれもタブの id を受け取り、呼んだ Window が今持っているタブのページだけを動かす。画面が動き出す前にページが置かれることも、あとで置かれることもあるので、画面は動き出したときに 1 回置き、native 側は置いたときに `detached-window-browser-held` を送る（画面はそれでもう 1 回置く）。
- **置き場所**：決め方は Main Window と同じで、`page_frame.rs` が受け持つ（[browser-and-proxy.md](browser-and-proxy.md) の「ページを置く座標」）。macOS は、ページごとに「どの Window の画面の view を基準にするか」を覚え、その view の枠が変わったら置き直す（Detached Window の大きさを変えると、ページも合う）。Linux は、画面が大きさの変化を見て置き直す。
- **ページからの知らせ**は、全部の webview には送らない（`emit` を使わず `emit_to`）。
  - ページの地の色も、そのタブを今持っている Window の画面にだけ送る（`browser-ground`・`detached-window-browser-ground`。[browser-and-proxy.md](browser-and-proxy.md) の「ページを置く座標」）。
  - キー（リーダーと Shortcut。`kisui-key:`）は、そのタブを今持っている Window の画面にだけ送り、キーもその画面に向ける。Main Window なら `browser-key`、Detached Window なら `detached-window-browser-key`。Detached Window の画面は、受けたキーを Detached Window のリーダー（下の「利用者に見える操作」）に渡し、リーダーに入らないキーなら、キーをページに戻す。Main Window の画面には届かないので、Detached Window のページで押したリーダーが、見えていない Main Window の操作を動かすことはない。
  - タブの状態（URL・題・読み込み中か・戻る先と進む先・favicon・読み込みの失敗・ページの Esc・ページが開いた新しい Window・ページが自分を閉じた）とダウンロードは、Main Window の画面にだけ送る。状態の持ち主が Main Window の画面だから（サイドバーのタブの行の題、覚えるタブの URL は、タブが Detached Window にある間も変わり続ける）。Detached Window の画面に URL バーなどを足すときは、上の「中継の形」のとおり、Main Window の画面から native 側を通して渡す。
- **ページが開く新しい Window**（`target=_blank`・`window.open`）は、開いた元が Detached Window にあっても、今までどおり Main Window のワークスペースのタブにする。
- **Detached Window を閉じると、タブも閉じる。** Window が閉じると、そこに置いたページも壊れる。native 側は、タブについて覚えていることを忘れ、Main Window の画面に `browser-closed`（ページが自分を閉じたときと同じ知らせ）を送り、画面がタブを閉じる。Main Window でそのタブを閉じたとき（`browser_close`）は、native 側がページを壊し、Detached Window も閉じる。
- **ページだけを作り直す**（通信を記録するプロキシが替わったとき。ページは、プロキシを作るときにしか決められない。#614）：「タブを閉じる」（`browser_close`）とは分け、`browser_discard`（Main Window の画面だけ。引数はタブの id）でページだけを壊す。Window は閉じず、タブも持たせたまま残る。そのあと Main Window の画面が `browser_open` を呼ぶと、native 側は、そのタブを持っている Detached Window の中に、隠したページを作り、`detached-window-browser-held` を送る。置き場所と大きさは、移したときと同じく、Detached Window の画面が測って `detached_browser_bounds` で決める（`browser_open` に渡された場所は使わない）。読み込み直しになるのは Main Window のタブと同じ。
- パスキーのログイン（外のブラウザから戻ったとき。`passkey.rs`）で前に出すのは、そのタブを今持っている Window。

まだ無いもの：Detached Window の中の URL バー・ページ内検索の欄・読み込みの失敗の表示・リーダーの案内。macOS で、Detached Window の画面の上に浮かべるもの（`browser_layer` に当たるもの。浮かべるものがまだ無い）。

開発のときは、Main Window の DevTools（debug のビルド）から呼ぶ。タブの id は `browser_tabs_load` で分かる（シークレットのタブは出ない）。移せるのは、一度出したことのあるタブ。

```js
const { invoke } = window.__TAURI_INTERNALS__;
const { tabs } = await invoke("browser_tabs_load"); // id・url・title
const label = await invoke("browser_detach", { tab: tabs[0].id });
await invoke("browser_attach", { tab: tabs[0].id });
```

## Terminal tab を移す

Terminal tab（マシンと、そのマシンの `kisui serve` のワークスペース）を、Main Window から Detached Window へ移し、また戻す（#609）。移動であって複製ではない：同じ Terminal tab を 2 つの Window に同時に描かない（ターミナルの行数と列数は 1 つしか持てない）。

利用者に見える操作は、下の「利用者に見える操作」。

### 接続は Main Window の画面が持ったまま

`kisui serve` への接続は、タブが Detached Window にある間も、Main Window の画面が持つ。Detached Window の画面は自分ではつながず、native 側を通して Main Window の画面に中継してもらう。

- `kisui serve` が受け付ける GUI は 1 つだけで（2 つ目の `session.hello` で 1 つ目が切られる）、`term.ack` による流量の調整も受け手が 1 つである前提（[gui-protocol.md](gui-protocol.md) の「ターミナル」）。
- シェルと中のプログラム（`shj` など）は `kisui serve` の側で動いているので、移しても戻しても止まらない。画面は、移った先で `term.attach` で画面の状態を取り直す。

```text
Detached Window の画面 ──detached_term_send──▶ native 側（確かめる）──term-from-detached──▶ Main Window の画面 ──▶ kisui serve
Detached Window の画面 ◀──detached-window-term── native 側（確かめる）◀──detached_term_deliver── Main Window の画面 ◀── kisui serve
```

中継の形は、上の「中継の形」のとおり（Main Window の画面が受けて行う。画面どうしは直に送り合わない）。native 側の `Connections` の 1 本を 2 つの画面で使う形にはしなかった：その形では、native 側が JSON-RPC の全部の行を読んで、返事を要求の id で、出力をターミナルの id で振り分け、どのペインがどのタブのものかも `workspace.changed` を読んで自分で追うことになる。Main Window の画面は、もうそれを全部持っている。

### 移す・戻す

- **移す**：`term_detach`（Main Window の画面だけ。引数はマシン `machine` と、`kisui serve` のワークスペースの id `workspace`）。native 側が Detached Window を 1 つ作り、その Window にタブを持たせて（`Held::Terminal`）、ラベルを返す。もう Detached Window にあるタブは断る。
- native 側は、タブを持たせたことを、その Detached Window の画面に `detached-window-term-held` で知らせる。画面は、動き出したときにタブの状態を頼む（`hello`）が、タブを持たされる前に動き出していると native 側に断られるので、この知らせで頼み直す。
- **戻す**：`term_attach`（Main Window の画面だけ）。native 側がタブを手放させてから、Detached Window を閉じる。タブは閉じない。
- **Main Window の画面への知らせ**：どちらのあとも、native 側が `term-detached`（`machine`・`workspace` と、持っている Detached Window の `label`。Main Window に戻った・Detached Window が閉じたら `null`）を送る。Main Window の画面の中継（`TermRelay`）は、これで中継を始め、やめる。
- マシンとワークスペースの id は、Main Window の画面が決めた文字で、native 側は中身を見ない（同じタブを 2 つの Window に持たせないことと、Detached Window の画面からの要求の相手を確かめるのに使う）。無いタブ（つないでいないマシン・閉じたワークスペース）を持たせた Window は、Main Window の画面が閉じる。

### 中継するもの

Detached Window の画面は、ターミナルの持ち物（`TermGroup`・`TermLink`）を Main Window と同じように使う。それらが `kisui serve` に頼む口（`TermPort`）を、中継（`DetachedTermClient`）が満たす。

| 向き            | もの        | 中身                                                                                                                                                                                                                                       |
| --------------- | ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Detached → Main | `hello`     | 画面が動き出した。タブの状態を送ってほしい（画面が聞き始める前に送られた状態は、受け取れないため）。`client` は、この画面（読み込み 1 回分）を見分ける文字                                                                                 |
| Detached → Main | `request`   | `kisui serve` への要求（`id`・`method`・`params`）。返事は同じ `id` の `reply`                                                                                                                                                             |
| Detached → Main | `ack`       | `term.ack`（画面が `seq` までの出力を書き終えた）                                                                                                                                                                                          |
| Detached → Main | `app`       | App のペインの `app.ack`・`app.leave`                                                                                                                                                                                                      |
| Main → Detached | `state`     | タブの状態：`kisui serve` のワークスペースのうち、ペインの並びを決める部分（`id`・`terms`・`extras`・`layout`・`titles`・`places`・`focused`。フォルダやブランチは渡さない）と、つながっているか。タブが無くなったら `workspace` は `null` |
| Main → Detached | `pane`      | `term.create` で足したターミナルの id。返事より先に送る（一覧の知らせより先に返事が届いても、native 側がそのターミナルを通すように）                                                                                                       |
| Main → Detached | `reply`     | 要求の返事（`result` か `error`）。`client` は、頼んだ画面の `client`                                                                                                                                                                      |
| Main → Detached | `event`     | ターミナルの通知（`term.output`・`term.exit`・`term.title`）                                                                                                                                                                               |
| Main → Detached | `app`       | App の通知（`app.message`・`app.exit`）                                                                                                                                                                                                    |
| Main → Detached | `connected` | そのマシンにつなぎ直した。画面の状態を取り直す                                                                                                                                                                                             |

### App のペイン

App のペイン（`docs/design/gui-protocol.md` の「App のペイン」）も、この Window で描く。App とやりとりする口（`features/apps/link.ts`）を、Main Window と同じように、中継の上に作る（`DetachedTermClient.apps`）。App のプロセスは `kisui serve` の側にいるので、移しても戻しても動き続ける。`app.ack` による流量の調整は、ターミナルと同じで、端から端まで 1 本。

Main Window と違うところ：

- URL は開けない（ブラウザを開くのは Main Window の画面だけ）。App の頼みなら App に理由を返し、人がリンクを押したときは、ペインの下に少しの間だけ理由を出す。
- 隣のターミナルは、Main Window と同じものを使う（App の Pane を下に分けて足したものを、`state` の `places` で見つける）。ただし、この Window で足すターミナルに、App の環境変数は付かない（下の「native 側が確かめること」のとおり、`term.create` の `env` は書けない）。`shj` のコマンドは、ワークスペースのリンクで App に届く。
- 部品の大きさなどの記録（境目の位置）は、読みも書きもしない。

### native 側が確かめること

決めるのは native 側（`detached_term.rs`）で、画面の言い分は使わない。

- `detached_term_send` は `from_detached`。相手のタブ（`machine`・`workspace`）は、呼んだ Window が今持っているものでなければ断る。
- **Detached Window の画面は、自分のタブ以外に入力を送れない。** 要求と `term.ack` は、その Window のタブのもの（ワークスペースの id・ターミナルの id・ペインの id）だけを通す。ほかのタブの `term.input` は断る。
- 中継できる要求は、タブの中で完結するものだけ：`term.attach`・`term.close`・`term.restart`・`term.resize`・`term.input`・`term.list`・`term.create`・`pane.focus`・`layout.resize`・`layout.swap`・`extra.close`・`media.read`・`app.open`・`app.send`。ほかの要求（ワークスペース・ファイル・DB など）は断る。このうち `layout.resize`・`layout.swap` は `kisui serve` に送らず、ペインの配置を持つ Main Window の画面が済ませる（`gui-protocol.md` の「ペインの配置」）。
- 要求に書ける項目も決まっている。`term.create`・`term.restart` の `shell`・`env` は書けない（始めるシェルは、Main Window の画面が設定から付ける）。
  画面が送る項目と native 側が通す項目がずれると、要求ごと断られ、操作が黙って効かなくなる。項目の表を `detached_term_methods.json` にも書き、native 側のテストと、画面のテスト（`app/desktop/src/features/serve_panes/detached_relay.ts` の `FIELDS`。`protocol.ts` に項目を足すと、送るかを決めるまで型の検査が落ちる）が、それぞれ自分の側と比べる。
- **Detached Window の画面は、自分のタブ以外の出力を受け取らない。** `detached_term_deliver`（Main Window の画面だけ）は、宛先の Window が今持っているタブのターミナルの通知だけを、`emit_to` でその Window の画面にだけ渡す。全部の webview に送る `emit` は使わない。
- どのペインがタブのものかは、Main Window の画面が渡す `state`（と `pane`）で、native 側が覚え直す。ペインの一覧の持ち主は `kisui serve` で、受け取っているのは Main Window の画面。別のタブの `state` は断る。
- Detached Window の画面が読み込み直されると、要求の `id` はまた 1 から始まるので、`id` だけでは、前の画面の要求への遅れた返事と、新しい画面の要求の返事を見分けられない。画面は `hello` で、自分（読み込み 1 回分）を見分ける文字 `client` を名乗り、Main Window の画面は、返事に、頼んだ画面の `client` を付ける。Detached Window の画面は、自分の `client` でない返事を捨てる（Main Window の画面も、頼んだ画面がもう替わっていれば渡さないが、送る順番を待っている返事と、新しい `hello` が届く前の返事は止められないので、決めるのは受け取る側）。`hello` を送る前の要求は、Detached Window の画面の側で失敗にする。
- native 側が断った要求は、Detached Window の画面では `not_found` の失敗になる（閉じたばかりのペインへの行き違いの要求と同じ扱い。`TermLink` は「ターミナルがもう無い」と扱う）。まとめて渡されたものは、断るものだけを外し、残りの順は変えない。
- `term.list` の返事（そのマシンのターミナルの全部）は、Main Window の画面が、そのタブのものだけにして返す。

### 順と、流量の調整

- **順を保つ**：どちらの向きも、native 側への頼みは 1 つずつ送り、待っている間に溜まった分は、次の 1 回でまとめて送る（`Batcher`）。キーの入力も、出力（`seq` の順に書く）も、入れ替わらない。出力 1 つごとに native 側を呼ばないので、大量の出力でも呼ぶ回数は増えすぎない。
- **流量の調整は、端から端まで 1 本のまま**：`term.ack` を `kisui serve` に送るのは、Detached Window の画面が出力を書き終えたとき（`TermLink`。Main Window で描くときと同じ）で、Main Window の画面は自分では返さず、渡すだけ。Detached Window の画面が遅れると `kisui serve` が送るのを待つので、中継の途中（Main Window の画面・native 側・Detached Window の画面）に溜まる出力は、ターミナルごとに `kisui serve` の決めた量（256 KiB）まで。`yes` のような大量の出力でも、どちらの画面も固まらない。`pane-apps/terminal/ui/tests/detached_window.ts` の「流量の調整は端から端まで 1 本」が見張る。

### 人に聞く Dialog

人に聞く Dialog（ssh の質問 `askpass`、ペインへの操作を毎回聞く確認、手元の PC に届くのを時間を決めて許す確認）は、タブが Detached Window にある間も、**Main Window に出す**。

- どれも、マシンの接続か、Pane の中のコマンドの頼み（`pane.relay` など）についてのもので、1 つのタブの画面の中のものではない。受けるのは今までどおり Main Window の画面だけ。
- 中継は、ターミナルの通知（`term.output`・`term.exit`・`term.title`）と要求の返事しか Detached Window に渡さないので、Dialog になる知らせは Detached Window の画面に届かない。だから 1 回だけ出る。
- 出せるか、出せないときに断るかの決まりは、今までと変わらない（中継は、Dialog の道に触らない）。

### Detached Window での描画

Detached Window の画面（`app/desktop/src/views/detached_window/page.tsx`）は、ターミナルのペインを、Main Window と同じ部品（`views/modules/apps/serve_panes.tsx` と、`pane-apps/terminal/ui/views/` の `TerminalView`）で、Window いっぱいに描く。ペインの持ち物も Main Window と同じ `TermGroup`・`TermLink` で、Main Window の画面から届くタブの状態（`state`）で作り、保つ（`app/desktop/src/features/serve_panes/detached_terminal.ts`）。

- **使えるもの**：キー入力・IME・貼り付け・Window の大きさに合わせた行数と列数の変更、選んだ文字のコピー。そのタブの中で完結する操作のうち、ペインを分ける・閉じる・フォーカスしているペインだけを出す（Main Window と同じ Shortcut。割り当ては `commands.ts` のものをそのまま使う。`app/desktop/src/features/serve_panes/detached_keys.ts`）、ペインを押してキーを向ける、Pane border をドラッグして動かす。
- リーダーと、Main Window の操作の Shortcut は、この Window では何もしない。ターミナルのプログラムにも渡さない（Main Window でも渡らないキー）。
- macOS の「閉じる」（Cmd+W）は、メニューが先に受ける。Terminal tab を持つ Detached Window では、native 側がその Window の画面に `detached-window-close-pane` を送り、画面がキーを向けているペインを閉じる（Main Window の Cmd+W と同じ）。最後のターミナルを閉じると、`kisui serve` がタブごと閉じる。
- フォーカスしているペインだけを出している状態は、画面ごとに持つ（Main Window の同じ状態とは別）。
- ターミナルの部品が画面に頼むもの（OS のクリップボード・ファイル転送・OS の通知・人に聞く Dialog）は、画面ごとに渡す（`app/desktop/src/views/modules/apps/program_view.ts` の `ProgramOutside`）。Detached Window の画面が渡すもの（`views/detached_window/program_outside.ts`）は、native 側の命令を使わない：文字のコピーは webview の Clipboard API、プログラムからのクリップボードの読み取りとファイル転送は聞かずに断る、OS の通知は出さない。

### Main Window の側

- タブが Detached Window にある間、Main Window はそのタブのペインを描かない（描くと、2 つの画面が同じターミナルの大きさと `term.ack` を取り合う）。そのタブを選んでいる間は、空のターミナルの上に「Detached Window に出している」と 1 行だけ出す。ペインの部品を外すので、Main Window の `TermLink` は出力を受けず、`term.ack` も返さない。
- キーを向けているペインを `kisui serve` に知らせる（`pane.focus`）のは、描いている画面だけ。Main Window の `TermGroup` は、タブが Detached Window にある間は知らせず、`kisui serve` が覚えているフォーカス（`Workspace.focused`）に合わせる（両方が知らせると、互いの知らせを食い違いと見て送り直し続ける）。
- タブが Main Window に戻ると、ペインの部品が付き直り、`term.attach` で画面の状態を取り直す。大きさが違えば `term.resize` を送る。

### タブと Window の終わり

- タブが閉じた（シェルが終わった・Main Window で閉じた。つながっている `kisui serve` の一覧からワークスペースが消えた）ら、Main Window の画面がタブを Detached Window から外す（`term_attach`。持っているタブが無くなった Window は、native 側が閉じる）。マシンの接続を外したときも閉じる。切れている間（つなぎ直している間）は閉じない。
- **利用者が Detached Window を閉じると、そのタブも閉じる。** 確認は、Main Window でタブを閉じるときと同じ。
  - native 側は、Terminal tab を持つ Detached Window の閉じる頼み（`WindowEvent::CloseRequested`。Window の閉じるボタンなど）を止めて、Main Window の画面に `term-detached-close`（`machine`・`workspace`・`label`）を送り、Main Window を前に出す。
  - Main Window の画面は、Main Window でタブを閉じるときと同じ手順でタブを閉じる（`closeTermTab`）。プログラムが動いていれば、同じ確認の Dialog が Main Window に出る。取り消せば、タブも Detached Window もそのまま。
  - タブが閉じたら、上のとおり Main Window の画面が Detached Window を閉じる。つながっていないマシンのタブは、記録から外すだけで、そのときも Detached Window を閉じる。
  - Main Window の画面に知らせを送れなかったときは、止めずに閉じる（タブは Main Window に戻る）。native 側に分かるのは送れたかだけで、Main Window の画面が聞いていない間（読み込み直している間など）は、送れても、だれもタブを閉じない。そのときは Detached Window は閉じず、読み込みが終わってから、もう一度閉じると届く。
- Detached Window が、タブを持ったまま閉じた（Main Window が閉じた、など）ら、native 側はペインを忘れ、`term-detached`（`label` は `null`）を Main Window の画面に送る。シェルには何もしない。

### まだ無いもの

- 利用者に見える、移す・戻す操作と、Main Window のタブの一覧の印（全部の種類のタブがそろってから足す）。
- Detached Window でのリーダー。キーだけでフォーカスするペインを移す・ペインを入れ替える・Pane border を動かす（リサイズモード）は、リーダーと一緒に足す（#614 の完了条件）。今は、マウスで行う。
- Detached Window での、ターミナルでないペイン（動画・画像・PDF）の中身。場所だけ取り、描けないことを 1 行で伝える（閉じることはできる）。
- Detached Window での、URL を開く・OS の通知・ファイル転送・プログラムからのクリップボードの読み取りと画像の書き込み（どれも native 側の命令が Main Window の画面だけのもの）。
- マシンの色（アクセント）。

開発のときは、Main Window の DevTools（debug のビルド）から呼ぶ。Detached Window が開いてタブがそこに描かれ、`term_attach` で Main Window に戻る。

```js
const { invoke } = window.__TAURI_INTERNALS__;
const { list } = JSON.parse(
  localStorage.getItem("kisui-terminal.guiWorkspaces"),
);
const tab = list[0].tabs.find((t) => t.kind === "term"); // target（マシン）・ws（kisui serve のワークスペースの id）
const label = await invoke("term_detach", {
  machine: tab.target,
  workspace: tab.ws,
});
await invoke("term_attach", { machine: tab.target, workspace: tab.ws });
```

## Database tab を移す

Database tab（接続を書いたマシンと、その接続。書きかけの SQL と結果のタブを持つ）を、Main Window から Detached Window へ移し、また戻す（#611）。移動であって複製ではない：同じ Database tab を 2 つの Window に同時に描かない。

利用者に見える操作は、まだ無い（開発のときに、Main Window の DevTools から native 側の命令を呼ぶ。下の「まだ無いもの」）。

### 状態も接続も Main Window の画面が持ったまま

Terminal tab とは中継の形が違う。Terminal tab は、ペインの状態を `kisui serve` が持ち、Detached Window の画面が `kisui serve` への要求を中継してもらう。Database tab の状態（書きかけの SQL・結果のタブ・実行中の印・テーブルの構造）は、`kisui serve` ではなく Main Window の画面が持つ（`pane-apps/db-client/ui/features/controller.ts`）。だから：

- **Detached Window の画面は、Main Window の画面が渡す状態を描くだけ。** そこでした操作（SQL を書く・実行する・取り消す・結果のタブとページを切り替える・並べ替える・データと Structure を切り替える）は、Main Window の画面に渡し、Main Window の画面が、Main Window の Database tab の画面でしたのと同じに行う。
- **Detached Window の画面は、`kisui serve` への要求（`db.query` など）を送れない。** どの接続（マシン・接続・変種）に何を送るかは、Main Window の画面が、そのタブの記録から決める。
- 書きかけの SQL を記録（webview の localStorage `kisui-terminal.dbTabs`）に書くのは、今までどおり Main Window の画面だけ。Detached Window で書いた SQL も、Main Window の画面が受けて書く。
- 結果は Main Window の画面のメモリにあるので、移しても戻しても残る。戻すと、書きかけの SQL と結果を保ったまま続けられる。

```text
Detached Window の画面 ──detached_db_send──▶ native 側（確かめ、タブの id を付ける）──db-from-detached──▶ Main Window の画面 ──▶ kisui serve
Detached Window の画面 ◀──detached-window-db── native 側（宛先とタブを確かめる）◀──detached_db_deliver── Main Window の画面
```

### 移す・戻す

- **移す**：`db_detach`（Main Window の画面だけ。引数はタブの id `tab`）。native 側が Detached Window を 1 つ作り、その Window にタブを持たせて（`Held::Database`）、ラベルを返す。もう Detached Window にあるタブは断る。タブの id は Main Window の画面が決めた文字で、native 側は中身を見ない。無いタブを持たせた Window は、Main Window の画面が閉じる。
- native 側は、タブを持たせたことを、その Detached Window の画面に `detached-window-db-held` で知らせる（画面が先に動き出していたら、状態を頼み直す）。
- **戻す**：`db_attach`（Main Window の画面だけ）。native 側がタブを手放させてから、Detached Window を閉じる。タブは閉じない。
- **Main Window の画面への知らせ**：どちらのあとも、native 側が `db-detached`（`tab` と、持っている Detached Window の `label`。Main Window に戻った・Detached Window が閉じたら `null`）を送る。Main Window の画面の中継（`DbRelay`）は、これで中継を始め、やめる。

### 中継するもの

| 向き            | もの                                                                                  | 中身                                                                                                                                                   |
| --------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Detached → Main | `hello`                                                                               | 画面が動き出した。タブの状態を送ってほしい。`client` は、この画面（読み込み 1 回分）を見分ける文字                                                     |
| Detached → Main | `sql`                                                                                 | 入力欄の SQL が変わった。`seq` は、その画面が書いた順                                                                                                  |
| Detached → Main | `run`                                                                                 | 入力欄の字 `text` のうち `from`〜`to` を実行する。結果は `into`（`active`・`new`）の先                                                                 |
| Detached → Main | `page`・`sort`・`cancel`・`result`・`stepResult`・`closeResult`・`keepResult`・`view` | 結果の場所の操作（`tab` は結果のタブの名前）                                                                                                           |
| Detached → Main | `fieldOpen`・`fieldSend`・`fieldClose`                                                | 入力欄のエディタ（[panes.md](panes.md) の「App の中の欄」）を、手元のマシンで始める・メッセージを渡す・終える。`field` は、その画面が付けた欄の番号    |
| Main → Detached | `field`                                                                               | 入力欄のエディタの知らせ：始まった・切れた・メッセージ・終わった                                                                                       |
| Main → Detached | `sql`                                                                                 | 入力欄の SQL と、受けた最後の `seq`                                                                                                                    |
| Main → Detached | `head`                                                                                | 見出し：接続の名前・今強めている権限・接続の種類                                                                                                       |
| Main → Detached | `run`                                                                                 | 結果のタブと実行中の印・出している結果のタブのテーブルの構造。行は、出している結果のタブのものだけ（結果のタブを切り替えると、そのタブの行を渡し直す） |

どれも `client` を付ける。

### native 側が確かめること

決めるのは native 側（`detached_db.rs`）で、画面の言い分は使わない。

- `detached_db_send` は `from_detached`。相手のタブ `tab` は、呼んだ Window が今持っているものでなければ断る。だから、**Detached Window の画面は、ほかのタブ・ほかの Window のタブに操作を渡せない。**
- 渡せるのは、上の表の操作だけで、項目の名前と形も決まっている（`OPS`）。表に無いもの（`kisui serve` への要求・接続やマシンを指す項目・木で選んだテーブルの仮のタブ `preview`）は断る。まとめて渡されたものは、断るものだけを外し、残りの順は変えない。
- `fieldOpen` で始まるのは、いつも SQL の入力欄のエディタ。どの App をどう始めるかは Main Window の画面が決め、Detached Window の画面は選べない。
- `detached_db_deliver`（Main Window の画面だけ）は、宛先の Window がそのタブを今持っているときだけ、`emit_to` でその Window の画面にだけ渡す（行き違いで、もう戻ったタブの状態を、別のタブを持つ Window に渡さない）。全部の webview に送る `emit` は使わない。
- Main Window の画面（`DbRelay`）も、native 側の付けた Window とタブが、自分の覚えているものと同じときだけ操作を行う。結果のタブの名前は、そのタブの結果のタブの中でだけ探す。
- **読み込み直したあとに取り違えない**：Detached Window の画面は `hello` で `client` を名乗る。Main Window の画面は、渡すものに今の `client` を付け、今の `client` でない操作を捨てる。Detached Window の画面は、自分の `client` でないものを捨てる。
- **打っている字を戻さない**：Detached Window の画面は入力欄の字を自分で持ち、変わるたびに `seq` を付けて送る。Main Window の画面は、受けた最後の `seq` を付けて SQL を返す。Detached Window の画面は、返ってきた `seq` が最後に送った `seq` と同じとき（書いた分が全部届いたとき）だけ、返ってきた SQL を入力欄に入れる。Main Window の側で SQL が書き換わったとき（`kisui db propose`）も、この形で届く。

tauri の権限（`capabilities/detached-window.json`）は変えない（知らせの listen だけ）。結果の表のセルのコピーは、Detached Window の画面が webview の Clipboard API で行う（native 側のクリップボードの命令は Main Window の画面だけのもの）。

### 人に聞く Dialog と、エージェントの頼み

人に聞く Dialog は、タブが Detached Window にある間も **Main Window に出す**（Terminal tab と同じ）。

- パスワード（`password_required`）：Detached Window で実行した SQL でも、Main Window に出る。
- `kisui db propose`：今までどおり Main Window の画面が受け、入力欄が空でなければ上書きを Main Window の Dialog で聞く。
- どちらも、聞く相手のタブが Detached Window にあれば、Main Window の画面が `main_window_focus` で Main Window を前に出し、答え終えたら `detached_window_focus` でその Detached Window を前に戻す（結果はそこに出る）。書いた SQL は、上の `sql` で Detached Window の入力欄に届く。
- `agent-permission` と、権限を時間を決めて強める操作：決めるのは `kisui serve` で、Window の側の動きは変わらない。強めている権限の字は、`head` で Detached Window の見出しにも出る。
- スキーマとテーブルの木（サイドバー）・DB の Dialog（書き出し・履歴・権限を強める）は Main Window にあり、Detached Window にあるタブにも効く（状態の持ち主が同じなので、結果は Detached Window に届く）。

### Main Window の側

- タブが Detached Window にある間、Main Window はそのタブの画面を描かない。そのタブを選んでいる間は、下のターミナルを覆って「Detached Window に出している」と 1 行だけ出す（`content_area.tsx` の `DbDetachedNote`）。
- タブが Main Window に戻ると、Main Window の画面がそのまま描く（書きかけの SQL と結果は、Main Window の画面が持ったまま）。

### タブと Window の終わり

- タブが閉じた（Main Window で閉じた）ら、Main Window の画面がタブを Detached Window から外す（`db_attach`。持っているタブが無くなった Window は、native 側が閉じる）。
- **利用者が Detached Window を閉じると、そのタブも閉じる。** native 側は、Database tab を持つ Detached Window の閉じる頼み（`WindowEvent::CloseRequested`）を止めて、Main Window の画面に `db-detached-close`（`tab`・`label`）を送る。Main Window の画面は、タブを閉じてから Window を閉じる。DB のタブを閉じるときに聞くことは無いので、Main Window は前に出さない。Main Window の画面に送れなかったときは、止めずに閉じる（タブは Main Window に戻る）。
- Detached Window が、タブを持ったまま閉じた（Main Window が閉じた、など）ら、native 側は `db-detached`（`label` は `null`）を送る。タブは閉じない。

### まだ無いもの

- 利用者に見える、移す・戻す操作と、Main Window のタブの一覧の印。
- Detached Window でのリーダーと、DB の Dialog。

開発のときは、Main Window の DevTools（debug のビルド）から呼ぶ。

```js
const { invoke } = window.__TAURI_INTERNALS__;
const { list } = JSON.parse(
  localStorage.getItem("kisui-terminal.guiWorkspaces"),
);
const tab = list[0].tabs.find((t) => t.kind === "db"); // id がタブの id
const label = await invoke("db_detach", { tab: tab.id });
await invoke("db_attach", { tab: tab.id });
```

## 種類の違う Pane を並べた Tab を移す

1 つの Tab に、ターミナル・内蔵ブラウザのページ・DB を並べているとき（[panes.md](panes.md) の「1 つの Tab に並べる」）は、並べた中身を全部、1 つの Detached Window へ移し、また全部戻す（#753）。操作は、ほかのタブと同じ（リーダーの `d`）。

### 1 つの Window が、中身を 2 つ以上持つ

- native 側は、Window ごとに、持っているタブの並びを覚える（`DetachedWindows` のラベル → `Held` の並び）。1 つのタブを持てる Window は、今までどおり 1 つ。
- **移す**：`browser_detach`・`term_detach`・`db_detach` を、中身ごとに呼ぶ（`features/workspaces/detach.ts`）。最初の中身で作った Window のラベルを、2 つめからは `into` に渡し、同じ Window に足す。`into` は、native 側が作ったラベルでなければ断る。移せないことのある内蔵ブラウザのページ（ページがまだ無い）を先に移し、途中で移せなければ、移した分を戻す。
- **戻す**：`browser_attach`・`term_attach`・`db_attach` を、中身ごとに呼ぶ。最後の中身を手放した Window を、native 側が閉じる（`release_and_close`）。
- **中身を 1 つ閉じた**：その Pane だけが無くなり、残りの Pane が広がる。最後の中身が閉じると、Window も閉じる。
- **利用者が Detached Window を閉じる**：中身を 2 つ以上持つ Window なら、native 側は閉じるのを止め、`detached-request` の `close`（native 側だけが送る。画面からは頼めない）で Main Window の画面に頼む。Main Window の画面は、Tab を閉じるときと同じ手順で、中身を全部閉じる（ターミナルでプログラムが動いていれば、確認の Dialog が Main Window に出る）。頼みには、その Window が持っている中身の並びを付け、どれを閉じるかはその並びで決める（Main Window の画面は、読み込み直すと、どの中身がどの Window にあるかを忘れている）。閉じて記録から無くなった中身は、Window からも外す：つながっていないマシンのターミナルのタブは、閉じても記録から外れるだけで、中継は Window から外さないので、ここで外さないと Window が閉じない。ページも、読み込み直す前に作ったものは画面が忘れているので、ここで native 側に閉じさせる（`features/workspaces/detach.ts` の `closeWindow`）。
- **一部だけが Detached Window に残ることがある**：マシンの Dialog で接続を外すと、そのマシンのターミナルだけが Window から外れ、つなぎ直しても Window には戻らない。Main Window は、中身が 1 つでも Window にあれば、Tab 全体を「Detached Window に出している」と扱う。行に印を付け、中身をほかの Tab の隣に並べることもできない。`d` は残りを戻し、選ぶと Window を前に出す。この間、Main Window から並びを分けること（ペインの Dialog の `o`）は断る。
- **次の起動で開き直す**：native 側は、中身ごとに、同じ位置と大きさを書く。どれを並べているかは、GUI のワークスペースの記録が持つので、Main Window の画面は、並べた中身が全部戻るのを待って、一緒に移す（`features/workspaces/restore_detached.ts`）。1 つでも開き直せなければ、どれも移さない（Main Window に、並べたまま残る）。

### 並びの持ち主は Main Window の画面のまま

```text
Detached Window の画面 ──detached_tab_send──▶ native 側（形を確かめ、ラベルを付ける）──tab-from-detached──▶ Main Window の画面
Detached Window の画面 ◀──detached-window-tab── native 側（宛先を確かめる）◀──detached_tab_deliver── Main Window の画面
```

- Main Window の画面（`features/workspaces/detached_tab.ts`）は、その Window が今持っている中身と、分割の木と、中身のマシンの名前と色（Pane の上の端の帯に出す。マシンが「ローカル」だけなら渡さない）と、Main Window で選んでいる中身を渡す。ターミナルと DB の中身は、これまでの中継（上の 2 つの章）が、タブごとに渡す。中身が 1 つのタブでも、同じ形で渡す。
- Detached Window の画面（`features/workspaces/detached_tab_screen.ts`）は、渡されたものをワークスペース 1 つの記録の形にして持ち、Pane の操作に、Main Window と同じもの（`features/workspaces/tab_panes.ts`）を使う。
- Detached Window の画面から渡せるのは、次の 4 つだけ（native 側の `detached_tab.rs` の `OPS`）。どれも `client`（画面の読み込み 1 回分を見分ける文字）を付ける。

| もの     | 中身                                                                                      |
| -------- | ----------------------------------------------------------------------------------------- |
| `hello`  | 画面が動き出した。並びを送ってほしい                                                      |
| `tree`   | 分割の木を変えた（Pane border・入れ替え）。`id` は並びの id、`seq` は、その画面が変えた順 |
| `close`  | 内蔵ブラウザ・DB の Pane を閉じる（ターミナルは、`term.close` で閉じる）                  |
| `active` | キーを向けている中身が替わった                                                            |

- どの Window からかは、native 側が付けたラベルで決まる。Main Window の画面は、`tree` を、その Window に出している並びのもので、今と同じ Pane が並んでいるときだけ書く。`close` は、その Window が持つページだけを閉じる。
- 動かしている Pane border を、古い並びで戻さない：Main Window の画面は、受けた最後の `seq` を付けて並びを返し、Detached Window の画面は、自分の変えた分がまだ届いていない並びを捨てる。
- どの Pane にキーを向けているか・1 つの Pane だけを出しているかは、Window ごとに持つ。移したときだけは、Main Window で選んでいた中身にキーを向ける（移してきた並びに、その中身が初めて入っていたとき）。Detached Window の `d` で戻したときは、その Window でキーを向けていた中身（`active`）に向ける。Main Window でもうその Tab を出していたら、戻す前に、向ける中身を決める（`detach.ts` の `returnFrom`）。ページは、戻って見えたときに自分にキーを向けるので、あとからターミナルを選ぶと、印だけがターミナルに移り、キーがページに残るため。ページを押したことは、native 側が、そのタブを今持っている Window の画面に知らせる（`detached-window-browser-focus`）。

### まだ無いもの

- Detached Window の中で、内蔵ブラウザ・DB・別のタブを隣に並べる・自分だけのタブに出す。Main Window に戻してから行う（ターミナルを分けることはできる）。

## 保存の形

次に起動したとき、終了したときに Detached Window にあったタブを、前回と同じ位置と大きさの Detached Window で開き直す（#616）。

### 覚えるのは native 側

- native 側（`detached_place.rs`）が、データのフォルダの `detached-windows.json` に書く（`browser-tabs.json` と同じ作り。自分だけが読めるファイルに、別の名前で書いてから置き換える）。新しい依存（`tauri-plugin-window-state` など）は足さない。
- 中身は、Detached Window にあるタブごとに、タブと、その Window の位置と大きさ（並べた中身は、同じ位置と大きさになる）（論理ピクセルの `x`・`y`・`width`・`height`。位置は枠を含む Window の左上、大きさは中身）。タブは、Browser tab と Database tab は id（`{"kind":"browser","id":…}`・`{"kind":"db","id":…}`）、Terminal tab はマシンと `kisui serve` のワークスペースの id（`{"kind":"term","machine":…,"workspace":…}`）。種類の名前は画面の `TabRef` と同じ。
- **Detached Window のラベルは書かない。** 起動のたびに native 側が作り直す。ファイルにラベルがあっても読まない。
- 初めの案（Main Window の画面がタブの記録に足す）はやめた。Main Window が閉じると、Detached Window も閉じていく。そのときに届く知らせ（タブが Main Window に戻った）で、画面が「Detached Window にある」を消してしまう。終わり方（Main Window を閉じる・アプリを終える）を見分けられるのは native 側だけなので、native 側が書く。

### いつ書くか

- Window がタブを持った・手放した（移す・戻す）・タブを持った Window が閉じた・Detached Window が動いた・大きさが変わったとき。少し（0.5 秒）待って、まとめて書く。書くのは、そのときの Window の形を測ったもの（しまっている間は、その前に測れたもの）。
- **アプリを終えるとき**（Main Window が閉じた・終える頼み `ExitRequested`・終わる直前の `Exit`）は、Detached Window を閉じる前に今の形を書き、そのあとは書かない。閉じていく Detached Window で、覚えたものを消さない。macOS の Cmd+Q は、`ExitRequested` も Window の `Destroyed` も無く `Exit` だけが来るので、そこで書く（待っている書き込みは、スレッドごと終わるため）。
- 利用者が Detached Window を閉じた（タブも閉じた）ときも、書き直す。書けずに残っても、次の起動でタブが無いので開かない（下）。

### 読むときに確かめること

ファイルは手で書き換えられるので、読むときに確かめる。合わないものは、その Window だけを捨てる。

- 版（`version`）が違う・JSON でない：全部捨てる。
- タブの形：Browser tab の id は native 側がタブに使う形（`browser.rs` の `valid_tab`）。ほかは、空でなく、256 バイトまでで、制御文字を含まない。知らない種類は捨てる。同じタブの 2 つめは捨てる。
- 位置と大きさ：有限の数で、位置は ±100000、大きさは 200〜16384 の間。数は 32 まで。
- 測ったものを書くときは、範囲の中に入れてから書く（とても小さくした Window も開き直す）。

### 開き直す

- native 側は、起動のときに読んだもの（まだ開き直していないタブ）を持つ。Main Window の画面は `detached_saved` でタブの一覧を聞く（位置と大きさは渡さない）。
- 画面（`features/workspaces/restore_detached.ts`）は、タブが戻るのを待ってから、ふつうの「移す」命令（`browser_detach`・`term_detach`・`db_detach`）を呼ぶ。native 側は Detached Window を作るとき（`detached_window.rs` の `open_for`）に、そのタブの位置と大きさを取り出して使う。利用者の操作で移したタブも、まだ開き直していなければ、覚えていた所に開く。
  - Terminal tab：マシンにつながって、そのマシンの `kisui serve` のワークスペースの一覧が届き、GUI のワークスペースの記録に入ってから。
  - Database tab：マシンにつながってから。
  - Browser tab：覚えていたタブを読み終えてから。ページ（子の webview）は、タブを初めて出すときに作られるので、先に作らせる（`pages.ts` の `preparePage`。出しているタブでも、ページを作り終えるまで待つ。待つのは、作ったばかりのタブを移すとき（#617）と同じ `page_waiters.ts`。`pageViews` が、出していないタブのページを隅の小さな四角で作って隠す）。作ってから移す。
- **タブが戻らなかったら、Detached Window を開かない。** タブが無くなっていた（GUI のワークスペースの記録に無い・`kisui serve` の一覧に無い・新しいタブのページ・内蔵ブラウザを使わない設定）・移せなかったときは、`detached_saved_drop` で native 側に捨てさせる。マシンにつながらないタブは待ったまま（native 側は、開き直していないタブも書くので、次の起動でまた待つ）。
- **開き直した Window は、Main Window で出しているタブのものだけが、キーを取る。** そのタブのペインは Main Window にもう無いので、キーを Main Window に残すと、打った字が消える。画面（`raise_detached.ts`）は、Main Window のキーがペインにあるとき（Dialog・サイドバーなどを使っていないとき）だけ、`detached_window_focus` を呼ぶ。まだ前に出せない Window には、native 側は何もしない。画面を読み終えて見せるときも、キーは、持っていた Window に残す（#601。見せるだけでキーが移る macOS では、見せる間だけ、キーを受けない Window にする）。前に出せるのは、見せ終えて、その画面が中身を描いてキーを受けられるようになってから（画面が `detached_window_ready` で知らせる。見せてから 1 秒たっても知らせが無ければ、受けられることにする）。先に前に出すと、その間に打ったキーがどこにも届かない。前に出せるようになったとき、Main Window がキーを持っていれば、`detached-request` の `ready`（native 側だけが送る）で知らせ、画面が、そのときの様子でもう一度決める：待つ間に Dialog を開いた・ほかのタブへ移ったなら、呼ばない。ほかのアプリを使っていれば、知らせない。知らせが届いたときに利用者がリーダーの途中なら、リーダーを閉じたときに決め直す（`raise_detached.ts` の `leaderLeft`）。前に出すよう頼んだのと行き違いに、利用者がリーダーに入ったら、画面は Main Window を前に戻して、リーダーを続ける（`raise_detached.ts` の `takeBack`）。利用者の操作で移したときは、いつも Detached Window がキーを取る。
- **画面の下にはみ出していた Window も、同じ位置に戻す。** macOS は、そのような Window を初めて見せるときに画面の中へ動かすので、native 側は見せたあとで位置を合わせ直す。
- **前のモニターがもう無いときは、見える所に出す。** native 側が、今のモニターの使える場所（タスクバーなどを除いた所）と比べ、題名の棒（上の 32 ピクセル）が上下は全部、左右は 100 ピクセル以上入るモニターが無ければ、主のモニターの真ん中に、入る大きさで置き直す（`fit`）。
- Detached Window の capabilities は変えない（画面には位置と大きさを渡さず、新しい命令は Main Window の画面だけが呼べる）。

## 画面のコードの置き場

- `app/desktop/src/views/detached_window/`：Detached Window の画面。`views/main_window/`・`views/clipboard_window/` とは互いに読まない。共に使う部品は `views/modules/`・`support/ui/components/` に置く（[frontend-structure.md](frontend-structure.md)）。
- `app/desktop/src/registry/detached.tsx`：Detached Window に出す、内蔵ブラウザのページと DB のタブ。画面（`views/detached_window/`）は、これを通してだけ App を使う。ページの部品は `pane-apps/browser/ui/views/detached/`。
- `app/desktop/src/features/workspaces/detached_window.ts`：画面にも Tauri にも触らない部分（今はラベルの見分けだけ）。
- `pane-apps/browser/ui/features/detached_page.ts`：Detached Window の画面が、そこに置いた Browser tab のページについて native 側に頼むことの受け口（`DetachedPageOs`）と、置く場所の決め方。本物は `pane-apps/browser/ui/infrastructure/detached_page.ts`。
- `app/desktop/src/views/modules/apps/serve_panes.tsx`：`kisui serve` が持つペインを、Pane の土台に渡す形にする。枠と帯は `program_pane.tsx`、中を描くのは登録した App の部品（`pane-apps/terminal/ui/views/terminal_view.tsx`）。Main Window と Detached Window の両方が使う。画面ごとに違うもの（クリップボード・ファイル転送・通知・Dialog）は `program_view.ts` の `ProgramOutside` で渡す。
- `app/desktop/src/features/serve_panes/detached_terminal.ts`・`detached_keys.ts`：Detached Window の画面の、Terminal tab の持ち物と、効くキー。
- `app/desktop/src/features/serve_panes/`：Detached Window に置いた Terminal tab の中継。`detached_relay.ts` に、画面どうしの取り決めと Main Window の画面の側（`TermRelay`）、`detached_relay-client.ts` に、Detached Window の画面の側（`DetachedTermClient`）。native 側に頼むことの受け口は `TermRelayOs` と `DetachedTermOs` で、本物は `app/desktop/src/infrastructure/tauri/detached_term.ts`。Main Window の画面の側を、接続とワークスペースの一覧につなぐのは `detached_relay-store.ts`（`features/compose.ts` が作る）。
- `pane-apps/db-client/ui/views/db_tab_view.tsx`：Database tab の画面。Main Window と Detached Window（`pane-apps/db-client/ui/views/detached_db_app.tsx`）の両方が使う。
- `pane-apps/db-client/ui/features/detached_relay-*.ts`：Detached Window に置いた Database tab の中継。Detached Window の画面の側（`-client.ts` の `DetachedDbClient`）と、Main Window の画面の側（`-main_window.ts` の `DbRelay`）と、渡し合うものの形（`-messages.ts`）。native 側に頼むことの受け口（`DetachedDbOs`・`DbRelayOs`）は、それぞれの側にある。本物は `pane-apps/db-client/ui/infrastructure/detached_db.ts`。Main Window の画面の側を Database tab の持ち物につなぐのは `detached_relay-store.ts`（`registry/tab_apps.ts` が作る）、Detached Window の画面の側の持ち物は `detached_db.ts`。
