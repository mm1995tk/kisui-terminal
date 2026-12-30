# kisui-terminal と shj の通信の取り決め

kisui-terminal（`kisui`）のターミナルの中で動く `shj` と `kisui` の取り決めは、リポジトリの根の [docs/protocol.md](../../../../docs/protocol.md) が正。この文書は、shijimi-editor の側で気を付けることだけを書く。

- 型は両方が自分の側に持つ（shj は `internal/core/internal/protocol/ctl`、kisui は根の `core/ctl`）。2 つのパッケージは互いに import しない。同じ名前の定数（環境変数・ソケットの名前）は同じ値に保つ。
- ペインで `shj` と打つと、shj は画面を出す前に、kisui に、そのターミナルの場所へ App の `editor`（`ui/gui/backend`）を出すよう頼む（`AppRequest` / `AppReply` / `AppResult`）。受けられたら、終わるのを待って、同じ終了コードで終わる。断られた（ペインの中で開いた別の端末で打ったときも。kisui がセッションを見て断る）・知らない（古い kisui）・2 秒で答えない・`--tui` を付けた・標準入出力が端末でない・引数やフォルダや環境変数が UTF-8 でない・tmux などの中、のどれかなら、いつものようにターミナルの中で動く。行の形は [docs/protocol.md](../../../../docs/protocol.md) の「ターミナルの場所に App を出す」、頼む側のコードは `shj/pane.go` と `ui/cli/ctlclient/app.go`。
- ターミナルの中で動く `shj` は、kisui の外と同じに動く。kisui に自分のことを名乗らない。
- 起動したら、環境変数 `SHIJIMI_GUI_PRIMARY` を自分の環境から消す。`shj` が始めるプログラム（内蔵ターミナルのシェルなど）は、その変数が指すターミナルのものではないため。`SHIJIMI_GUI_WORKSPACE` も、操作用のソケットを開いたら消す（内蔵ターミナルの中の `shj diff` は、GUI のワークスペースのエディタではなく、この `shj` に届く）。

## shj の操作用のソケット

`shj diff`・`shj exec` などのコマンドと、エージェントの skill が使う（`ctl.Request`・`ctl.Response`）。shijimi-editor が持ち主で、版は付けない。足すのは新しい命令（`cmd`）で、知らない命令は `shj` がエラーで返す。意味を変える・消す必要が出たら、そのときに版を足す。

前の版の `kisui` は、サイドバーの変更の一覧で押したキーを `{cmd: "changes-key", line}` で送ることがある。この命令は無くしたので、知らない命令として断る。
