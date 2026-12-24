# kisui-terminal と shj の通信の取り決め

kisui-terminal（`kisui`）と、欄の中で動く shj は、版がずれることがある。この文書は、2 つのアプリのあいだの通信の取り決めと、その版の決まりを定める。2 つのアプリ専用の取り決めで、一般的な API ではない。機能は遠慮なく足してよい。

プロトコル専用のリポジトリは作らない。取り決めは持ち主の側に文書として置く。shj → kisui の持ち主は kisui-terminal なので、その版の決まりは [docs/protocol.md](../../../../docs/protocol.md)（リポジトリの根の docs）が正で、この文書は shijimi-editor の側（kisui → shj と、shj が送る側の型）の置き場。Go の型を共有するための別のパッケージも作らない。型は両方が自分の側に持ち（shj は `core/internal/base/ctl`、kisui は根の `core/ctl`）、取り決めだけでつながる。両方を同じ内容に保つ。

## 2 本の取り決めと持ち主

| 向き | 内容 | 持ち主 | 版 |
| --- | --- | --- | --- |
| shj → kisui | プライマリの欄で名乗る `PrimaryHello` / `PrimaryReply`（`PrimaryHello.root` は shj が開いたフォルダの絶対パス。kisui はサイドバーの File tree の根をシェルの cwd でなくこれにする。`shj <フォルダ>` で開いたとき用。項目の追加なので版は上げない）、開いているファイルと差分モードの変更の一覧（`diff`）を知らせる `PrimaryFile`（`PrimaryReply` の `changes` で、kisui が一覧を出せると shj に知らせる。kisui-terminal#19。PR との差分モードの一覧は `changesPR` と `PrimaryDiff.base: "pr"`。kisui-terminal#46。右側が HEAD のとき（PR の base ← HEAD）は `PrimaryDiff.right: "head"`。shijimi-editor#654。その各ファイルの viewed の状態は `DiffFile.viewed`。kisui-terminal#78。各ファイルに `shj mark` で残した印の数は `DiffFile.marks`。shijimi-editor#699・kisui-terminal#584。shj が信頼しないフォルダを制限モードで開いているときは `PrimaryFile.restricted`。shijimi-editor#693）、エクスプローラーのフォルダの git status `PrimaryFile.git`（`{status: {絶対パス: "XY"}, ignored: [絶対パス]}`。kisui はこれでサイドバーのファイルツリーの印を出し、自分では git を動かさない。kisui-terminal#583）、欄を開く `PaneRequest` / `PaneReply`（`op: "explorer"` で GUI のファイルエクスプローラに、`op: "changes"` でサイドバーの CHANGES にフォーカスを頼む。`op: "copied"` で、shj の中でマウスで選んだ文をコピーしたとき GUI の「コピーしました」を出させる（古い kisui は断るので、shj が自分で画面の下に出す。項目の値の追加なので版は上げない）。kisui-terminal#14・#45・#703）、環境変数 `SHIJIMI_GUI_PRIMARY` / `SHIJIMI_GUI_WORKSPACE`、ソケット `serve-primary.rpc` | kisui-terminal | あり（下） |
| kisui → shj | shj の操作用のソケット（`GUILinkPath` のリンク先）に送る命令（サイドバーの CHANGES の s・r・R・x・Space・: は新しい命令 `{cmd: "changes-key", line}`。kisui-terminal#45。x は shijimi-editor#654） | shijimi-editor | なし |

型と定数は `core/internal/base/ctl/ctl.go`（kisui の側は根の `core/ctl/ctl.go`）。詳しい動きは [gui-protocol.md](gui-protocol.md) の「プライマリの shj」。

## shj → kisui の版

- shj は `PrimaryHello` の `protocol` に、自分が話す版（`ctl.PrimaryProtocol`）を入れる。今は 1。
- `kisui` は受ける版の範囲（`server.MinPrimaryProtocol` 〜 `server.MaxPrimaryProtocol`）を持つ。今は 0〜1。
- **版のない `PrimaryHello`（この版より前の shj）は版 0 として受ける。**
- 範囲の外なら、`kisui` は名乗りを断る。返事は `{ok: false, error, code: "version", min, max}`（`min`・`max` は `kisui` が受ける範囲）。`ok: false` で接続を閉じるのは、ほかの断り方と同じ。
- 断られた shj は、プライマリでない欄の shj と同じに動く（ツリーを出し、欄は内蔵のターミナルを使う）。状態行に「kisui-terminal と shj の版が合わない」と出す（`gui.protocol`）。
- 古い `kisui` は知らない項目を無視するので、新しい shj の名乗りは版を見ずに受けられる。そのため、版の範囲で守れるのは「新しい `kisui` が古い shj を断る」向きと「新しい shj が、範囲を知っている `kisui` に断られる」向きに限る。

### 版を上げる決まり

- 項目を足すだけなら上げない。受け取る側は、知らない項目を無視する。足した項目を相手が知らなくても動くようにする。
- 項目の意味を変える、または消すときだけ上げる。上げたら、`kisui` が受ける範囲（Min / Max）を決めて、その版の違いをこの文書に残す。
- 版は shj 側の `ctl.PrimaryProtocol` と、`kisui` 側の範囲の上限（`MaxPrimaryProtocol`）を同時に見直す。

## kisui → shj

shj の一般の操作の仕組み（skill や herdr の連携も使う）なので、shijimi-editor が持ち主で、今は版を付けない。足すのは新しい命令（`cmd`）で、知らない命令は shj がエラーで返す。意味を変える・消す必要が出たら、そのときに版を足す。

### 行を渡す口（試作）

`shj --text-view <ファイル>` は、画面を描かずに、ファイルの行をデータで渡す（`ui/textview`）。GUI の編集画面の、スクロールの試作のためのもの。試作の間は、kisui と一緒に配った同じコミットの shj だけが相手なので、版は付けない。ヘルプには出さない。

標準入出力で、1 行に 1 つの JSON を送り合う。標準入力が終わると、shj も終わる。

| 向き | 内容 |
| --- | --- |
| shj → kisui | 最初に 1 回 `{event: "opened", total, cols, colors}`。開けなければ `{event: "failed", error}` を出して終わる |
| kisui → shj | `{id, from, to}`。行 `[from, to)` を頼む |
| shj → kisui | `{id, rev, from, lines: [{t: [[色の名前, 文字], …], g?: [桁, …], cut?}]}`。1 回に 2000 行まで。4000 文字を超える行は切って `cut` を付ける |
| shj → kisui | `{event: "changed", rev}`。色が付いたので、前に渡した行は古い |

色を付けるのは別に動かすので、最初の行は色の無いまますぐに渡せる。色の名前は `core/internal/base/style` のもの。

## 版の履歴

| 版 | 内容 |
| --- | --- |
| 0 | 版のない名乗り。`PrimaryHello` は `termId`・`socket`・`pid` |
| 1 | `PrimaryHello` に `protocol` を足した。`PrimaryReply` に `code`・`min`・`max` を足した（項目の追加だけで、意味は 0 と同じ） |
