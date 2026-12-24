# kisui-terminal と shj の通信の取り決め

kisui-terminal（`kisui`）と、ペインの中で動く shj は、版がずれることがある。この文書は、2 つのアプリのあいだの通信の取り決めと、その版の決まりを定める。2 つのアプリ専用の取り決めで、一般的な API ではない。機能は遠慮なく足してよい。

プロトコル専用のリポジトリは作らない。取り決めは持ち主の側に文書として置く（shj → kisui の持ち主は kisui-terminal なので、この文書はここにある。kisui → shj の側は [apps/shijimi-editor/docs/design/kisui-shj-protocol.md](../apps/shijimi-editor/docs/design/kisui-shj-protocol.md)）。Go の型を共有するための別のパッケージも作らない。型は両方が自分の側に持ち、取り決めだけでつながる。ソースは同じリポジトリにあるが、リモートや別に入れた shj では版がずれるので、この決まりは変わらない。

## 2 本の取り決めと持ち主

| 向き | 内容 | 持ち主 | 版 |
| --- | --- | --- | --- |
| shj → kisui | ペインで名乗る `PrimaryHello` / `PrimaryReply`（#551 から、kisui はどのペインの shj の名乗りも受ける。前はプライマリのペインだけ。受ける側の決まりだけが変わり、項目は変えないので版は上げない。名前の `Primary` はそのまま）、開いているファイルと差分モードの変更の一覧（`diff`）を知らせる `PrimaryFile`（`PrimaryReply` の `changes` で、kisui が一覧を出せると shj に知らせる。#19）、ペインを開く `PaneRequest` / `PaneReply`（`op: "explorer"` で GUI のファイルエクスプローラに、`op: "changes"` でサイドバーの CHANGES にフォーカスを頼む。`op: "copied"` で、shj の中でマウスで選んだ文をコピーしたとき GUI の「コピーしました」を出させる。値の追加なので版は上げない。古い kisui は断り、shj が自分で出す。#14・#45・#703）、環境変数 `SHIJIMI_GUI_PRIMARY` / `SHIJIMI_GUI_WORKSPACE`、ソケット `serve-primary.rpc` | kisui-terminal | あり（下） |
| kisui → shj | shj の操作用のソケット（`GUILinkPath` のリンク先）に送る命令（サイドバーの CHANGES で選んだファイルの差分は、既にある `{cmd: "diff", path}`。#19。CHANGES の s・r・R・x・Space・: は新しい命令 `{cmd: "changes-key", line}`。#45。x は shijimi-editor#654） | shijimi-editor | なし |

型と定数は、kisui の側が `core/ctl/ctl.go`、shj の側が `apps/shijimi-editor/core/internal/base/ctl/ctl.go`（同じ内容の写し）。ペインを開く `op: "open"` の `kind` は `"video"`・`"image"`・`"pdf"`（`path` は絶対パスのファイル。拡張子と大きさの上限は kisui が決める）と `"browser"`（`url`。ペインは作らず、GUI が手元のブラウザで開く。内蔵ブラウザ（#202）を有効にしていればワークスペースの新しいタブ、無効なら外部ブラウザ（#203）。もとは内蔵ブラウザのペインで開く意味だったが、#96 で外部ブラウザに変え、#203 で上のように変えた。どちらも GUI の中の開き方の変更で、項目は変えないので版は上げない。返事の `id` は空）。`image` と `pdf` は #15 で足した（項目の値の追加なので版は上げない。知らない `kind` を断る古い kisui には、shj が「開けない」と状態行に出す）。HEAD との差分モードの変更の一覧（`PrimaryFile.diff`、`PrimaryReply.changes`）は #19 で足した（これも項目の追加だけなので版は上げない。新しい shj が古い kisui に当たったときは、`changes` が返事に無いので、shj が自分の左に CHANGES を出す）。PR との差分モード（`Space g`）の一覧は #46 で足した：`PrimaryDiff.base`（`"pr"`。無いときは HEAD）と、返事の `PrimaryReply.changesPR`。shj は `changesPR` が返事にあるときだけ PR モードの一覧を送り、無ければ（古い kisui）今まで通り自分の左に出す。項目の追加だけなので版は上げない。その各ファイルの viewed の状態は #78 で足した `DiffFile.viewed`（bool。`base` が `"pr"` のときだけ入る。無ければ viewed でない。これも項目の追加だけなので版は上げない）。差分モードの右側（`PrimaryDiff.right`。`"head"` は HEAD、無いときと知らない値は作業ツリー。`base` が `"pr"` のときだけ `"head"` になる）は shijimi-editor#654 で足した。PR の base ← HEAD の組み合わせを知らせる。項目の追加だけで、`base` の意味（左側）は変わらないので版は上げない（古い kisui は右側を見ずに「PR」と出す）。CHANGES で比べるものを切り替える `x` は、kisui → shj の `changes-key` の値を足したもの（古い shj は断り、GUI はその文を出す）。ファイルツリーの git の印（`PrimaryFile.git`。`{status: {絶対パス: "XY"}, ignored: [絶対パス]}`。`XY` は `git status --porcelain` の 2 文字）は shijimi-editor 側の対の変更で足した。kisui はこれで印を出し、自分では git を動かさない。shj の制限モード（`PrimaryFile.restricted`、shijimi-editor#693）もあわせて写した（kisui は今は使わない）。どちらも項目の追加なので版は上げない（古い shj からは `git` が来ないので、ファイルツリーに印が出ない）。各ファイルの Mark（エージェントが `shj mark` で行に付ける「後で見て」の印。shijimi-editor#699）の数は #584 で足した `DiffFile.marks`（整数。0 なら省く。HEAD でも PR でも入る）。kisui はサイドバーの CHANGES のファイルの行に紫の `◆n` で出す。Mark が増えたり消えたりすると、shj が `PrimaryFile` の行を送り直す。項目の追加だけなので版は上げない（古い kisui は無視し、古い shj からは来ないので何も出ない）。shj が開いたフォルダ（`PrimaryHello.root`。絶対パス。`shj coneko-term` の引数のフォルダ、引数が無ければ起動した場所）は、`shj <フォルダ>` で開いたのにサイドバーの File tree の根がシェルの cwd のままになる不具合を直すために足した。kisui はそのペインに shj がいる間、サイドバーのフォルダをシェルの cwd でなくこれから求める。項目の追加だけなので版は上げない（古い shj からは来ないので、今まで通りシェルの cwd から求める）。詳しい動きは [design/gui-protocol.md](design/gui-protocol.md) の「プライマリの shj」。

## shj → kisui の版

- shj は `PrimaryHello` の `protocol` に、自分が話す版（`ctl.PrimaryProtocol`）を入れる。今は 1。
- `kisui` は受ける版の範囲（`server.MinPrimaryProtocol` 〜 `server.MaxPrimaryProtocol`）を持つ。今は 0〜1。
- **版のない `PrimaryHello`（この版より前の shj）は版 0 として受ける。**
- 範囲の外なら、`kisui` は名乗りを断る。返事は `{ok: false, error, code: "version", min, max}`（`min`・`max` は `kisui` が受ける範囲）。`ok: false` で接続を閉じるのは、ほかの断り方と同じ。
- 断られた shj は、名乗れなかった shj と同じに動く（ツリーを出し、ペインは内蔵のターミナルを使う）。状態行に「kisui-terminal と shj の版が合わない」と出す（`gui.protocol`）。
- 古い `kisui` は知らない項目を無視するので、新しい shj の名乗りは版を見ずに受けられる。そのため、版の範囲で守れるのは「新しい `kisui` が古い shj を断る」向きと「新しい shj が、範囲を知っている `kisui` に断られる」向きに限る。

### 版を上げる決まり

- 項目を足すだけなら上げない。受け取る側は、知らない項目を無視する。足した項目を相手が知らなくても動くようにする。
- 項目の意味を変える、または消すときだけ上げる。上げたら、`kisui` が受ける範囲（Min / Max）を決めて、その版の違いをこの文書に残す。
- 版は shj 側の `ctl.PrimaryProtocol` と、`kisui` 側の範囲の上限（`MaxPrimaryProtocol`）を同時に見直す。

## kisui → shj

shj の一般の操作の仕組み（skill や herdr の連携も使う）なので、shijimi-editor が持ち主で、今は版を付けない。足すのは新しい命令（`cmd`）で、知らない命令は shj がエラーで返す。意味を変える・消す必要が出たら、そのときに版を足す。

kisui が今送るのは `diff`・`changes-key` などで、エージェントが使う命令（`point`・`tour`・`mark`。shijimi-editor#700・#703・#705）は送らない。それでも `ctl.Request` の項目（`op`・`text`・`stops` と `TourStop`）は、写しを shj の側とそろえておくために `core/ctl/ctl.go` に写してある。

## 版の履歴

| 版 | 内容 |
| --- | --- |
| 0 | 版のない名乗り。`PrimaryHello` は `termId`・`socket`・`pid` |
| 1 | `PrimaryHello` に `protocol` を足した。`PrimaryReply` に `code`・`min`・`max` を足した（項目の追加だけで、意味は 0 と同じ） |
