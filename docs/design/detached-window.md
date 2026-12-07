# Detached Window：タブを別の Window に出す

複数のモニターで、片方に Browser tab、もう片方に Terminal tab を出して作業できるように、タブを 1 つ、別の OS の Window に移して表示する。その設計（#606）。

- 最初に開いた Window が **Main Window**。タブを 1 つだけ表示する別の Window が **Detached Window**（用語は [glossary.md](../glossary.md)）。
- 「Actions for this tab」の Dialog（コード上の名前は `tab-window` / `tab.window`）とは別のもの。取り違えないよう、Detached Window のコードの名前には `detached` を使う。

## 今あるもの（土台）と、これから足すもの

今あるのは土台だけで、利用者に見える操作は無い。

| もの | 今 |
| --- | --- |
| Detached Window を作る・閉じる・前に出す殻の命令 | ある（`detached_window.rs`） |
| 命令を呼んだ画面の検査（Main Window だけ／Main Window と Detached Window） | ある（`caller.rs`） |
| Detached Window の画面 | 空の画面（`app/src/ui/detached-window/page.tsx`） |
| Main Window を閉じたら Detached Window も全部閉じる | ある |
| タブを実際に移す（Terminal tab・Browser tab・Database tab） | 無い。種類ごとに足す |
| 利用者に見える操作とキー | 無い。全部の種類がそろってから出す |
| 位置と大きさを覚えて、次の起動で開き直す | 無い。下の「保存の形」のとおりに足す |

これから足すものの、利用者から見た動き：

- 1 つの操作で、Main Window のタブを Detached Window へ、Detached Window のタブを Main Window へ移す（同じ操作で行き来する）。同じタブを 2 つの Window に同時には出さない。
- タブが Detached Window にある間、Main Window のタブの一覧にはそのタブを印付きで出し、選ぶと Detached Window が前に出る。
- Detached Window でワークスペースやタブを切り替える操作をすると、Main Window が前に出て、そこで切り替わる。
- Detached Window を閉じると、そのタブも閉じる。Main Window を閉じると、Detached Window も全部閉じる。

## 状態の持ち主

**ワークスペースとタブの状態の持ち主は、Main Window の画面 1 つ。** Detached Window の画面は状態を書かない。

- 画面の記録（webview の localStorage）は、同じ origin の画面で共有される。2 つの画面が同じキーを読んで書くと、片方の書いたものをもう片方が古い中身で上書きする。だから書くのは Main Window の画面だけにする。
- `app/src/index.tsx` は、Detached Window の画面に記録の受け口（`KeyValueStore`）を渡さない。`app/src/architecture.test.ts` が、`ui/detached-window/` が `localStorage` などに触らないことを見張る。
- どのタブがどの Detached Window にあるかも、Main Window の画面が持つ。殻が持つのは、作った Detached Window のラベルの集合だけ（命令の検査に使う）。

**`kisui serve` への接続も、Main Window の画面が持つ。** `kisui serve` が受け付ける GUI は 1 つだけなので（[gui-protocol.md](gui-protocol.md) の「1 つの GUI だけ」）、Detached Window の画面は自分ではつながない。殻の `connect`・`send`・`disconnect` は Main Window の画面だけが呼べる。

**人に聞く Dialog や知らせを受けて処理するのも、Main Window の画面だけ。** ssh の質問（`askpass`）・OS の通知の答え（`notify-response`）・「閉じる」の頼み（`close-request`）などを両方の画面が処理すると、二重になる。

## 中継の形

Detached Window の画面が要るもの（ターミナルの出力、タブの状態）は、Main Window の画面が渡す。Detached Window の画面でしたこと（キーの入力、タブを戻す頼み）は、Main Window の画面が受けて行う。どちらも殻を通す。

```text
Detached Window の画面 ──命令──▶ 殻（呼んだ画面のラベルを確かめ、ラベルを付ける）──知らせ──▶ Main Window の画面
Detached Window の画面 ◀──知らせ── 殻（宛先のラベルを確かめる）◀──命令── Main Window の画面
```

- **画面どうしで直に知らせを送り合わない。** Detached Window の画面には、知らせを送る権限（`core:event:allow-emit`）を渡していない。渡すと、Detached Window の画面が Main Window の画面の受ける知らせ（`askpass` など）を偽って送れる。
- Detached Window → Main Window：Detached Window の画面が殻の命令を呼ぶ。殻は呼んだ webview が自分の作った Detached Window かを確かめ（`from_app_screen`）、そのラベルを付けて Main Window の画面に知らせる。どの Window から来たかは、画面の言い分ではなく殻が付けたラベルで分かる。
- Main Window → Detached Window：Main Window の画面が殻の命令を呼び（`from_main`）、殻が宛先のラベルを確かめてから、その Window の画面にだけ知らせる。
- この向きの命令と知らせは、タブの種類ごとに、要る分だけ足す。今あるのは、Detached Window が閉じたことを Main Window の画面に知らせる `detached-window-closed`（中身は閉じた Window のラベル）だけ。

知らせの受け方の決まり：

- tauri の `listen`（`@tauri-apps/api/event`）は、宛先を決めて送った知らせ（`emit_to`）も、全部の画面に送った知らせ（`emit`）も受け取る。宛先を絞るのは受ける側の指定で、送る側の `emit_to` だけでは絞れない。
- だから Detached Window の画面は、自分の Window 宛ての知らせだけを、自分のラベルを宛先に指定した listen で受ける。知らせの名前は `detached-window-` で始め、Main Window の画面が受ける知らせ（`shj-line`・`askpass`・`close-request`・`browser-…` など）と同じ名前を使わない。
- 殻が全部の画面に送っている知らせ（`connection.rs` の `shj-line` など）は Detached Window の画面にも届くが、Detached Window の画面はそれを聞かない。

## 命令の検査

殻の命令（`#[tauri::command]`）は、呼んだ webview を必ず確かめる（`app/src-tauri/src/caller.rs`）。

| 検査 | 通す画面 | 使う命令 |
| --- | --- | --- |
| `from_main` | Main Window | 既定。Detached Window を作る・閉じる・前に出す命令、`connect`・`send`・`disconnect`、ブックマーク、クリップボードの履歴、更新など |
| `from_app_screen` | Main Window と Detached Window | Detached Window で要る命令だけ。今は `ui_language`（画面の言葉。起動のときに読む） |
| `from_popup` | クリップボードの履歴の Window | 履歴の Window の命令 |

- Detached Window かどうかは、ラベルの形ではなく、殻が作って覚えているラベルの集合（`DetachedWindows`）で確かめる。
- ラベルは殻が作る（`detached-<番号>`。番号は使い回さない）。画面から受け取った文字をラベルにしない。内蔵ブラウザのタブ（子の webview。`browser-…`）と同じ始まりにしない。
- Browser tab を Detached Window に置くと、タブのページ（子の webview）は Detached Window の中に移る。その webview のラベルは `browser-…` のままで集合に無いので、そこからの命令はどの検査も通らない。
- 命令を足したら `from_main` にする。Detached Window で要るものだけを `from_app_screen` に広げ、`caller.rs` のテスト `every_command_checks_its_caller` の表に足す（表に無い命令が `from_app_screen` を使うと、テストが落ちる）。

tauri の権限（`app/src-tauri/capabilities/`）：

- Detached Window の画面の権限は `detached-window.json`。`webviews` で指す（`windows` では指さない。`windows` で指すと、その Window に置いた Browser tab のページにも権限が当たる）。
- ラベルは作るたびに変わるので、`detached-*` のワイルドカードで指す。`browser-` で始まるラベルには当たらない。`open_url.rs` のテスト `no_capability_for_remote_pages` が、capability の指し方がこの形だけであること、タブのページに当たらないことを見張る。
- 渡すのは知らせの listen だけ。クリップボードなどは、要るタブの種類を足すときに、要る分だけ足す。

`kisui` コマンドからは Detached Window を開けない・タブを移せない。Pane の中のプログラムが Window を増やせないようにするため、`window.run` の受け持ち（`app/src/features/` の `…Commands.ts`）には足さない（`architecture.test.ts` が見張る）。

## Window の動き

- 作る：`detached_window_open`（Main Window の画面だけ）。作った Window のラベルを返す。中身は Main Window と同じ `index.html` で、画面はラベルを見て Detached Window の画面を出す（`app/src/index.tsx`）。見えない状態で作り、画面の読み込みが終わってから見せる（白く光らないように。#594）。
- 閉じる：`detached_window_close`（Main Window の画面だけ）。利用者が Window の閉じるボタンで閉じたときも含めて、閉じたら殻がラベルを忘れ、`detached-window-closed` を Main Window の画面に知らせる。
- 前に出す：`detached_window_focus`（Main Window の画面だけ）。
- Main Window が閉じたら、殻が Detached Window を全部閉じる（残るとアプリが終わらない）。
- macOS の Cmd+W（メニューの「Close」）：Detached Window にフォーカスがあるときは、Window を丸ごと閉じない。今は何もしない（Main Window の画面にも送らない。送ると、見えていない Main Window のペインが閉じる）。何を閉じるかは、移すタブの種類ごとに決める。

利用者に見える操作ができるまでは、開発のときだけ、Main Window の DevTools（debug のビルド）から命令を呼んで確かめる。

```js
const label = await window.__TAURI_INTERNALS__.invoke("detached_window_open");
await window.__TAURI_INTERNALS__.invoke("detached_window_focus", { label });
await window.__TAURI_INTERNALS__.invoke("detached_window_close", { label });
```

## 保存の形

次に起動したとき、Detached Window を前回と同じ位置と大きさで開き直す（まだ作っていない）。

- 覚えるのは Main Window の画面（状態の持ち主）。タブの記録に、「Detached Window にある」ことと、その Window の位置と大きさ（論理ピクセルの `x`・`y`・`width`・`height`）を足す。殻は記録を持たない。
- 位置と大きさが変わったことは、殻が Main Window の画面に知らせる（Detached Window の画面は書かない）。
- 起動のとき、Main Window の画面がタブを読み込んだあと、Detached Window にあったタブごとに、殻に位置と大きさを渡して作らせる（`detached_window_open` に引数を足す）。覚えた位置が今のモニターの外なら、殻が見える所に置き直す。
- Detached Window のラベルは起動のたびに作り直すので、記録には書かない。

## 画面のコードの置き場

- `app/src/ui/detached-window/`：Detached Window の画面。`ui/main-window/`・`ui/utilities/` とは互いに読まない。共に使う部品は `ui/modules/`・`ui/components/` に置く（[frontend-structure.md](frontend-structure.md)）。
- `app/src/features/workspaces/detachedWindow.ts`：画面にも Tauri にも触らない部分（今はラベルの見分けだけ）。
