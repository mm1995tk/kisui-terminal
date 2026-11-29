# 外部ブラウザ

shijimi-editor には、ブラウザも、URL を開くコマンドも入っていません。Web ページは、手元のマシンのブラウザで開きます。リモートの VM で動かしている開発サーバーは、`ssh -L <手元のポート>:127.0.0.1:<サーバーのポート> <ホスト>` で自分でポートを転送し、手元のブラウザで `http://localhost:<手元のポート>` を開きます。kisui-terminal では、その必要はありません（下を見てください）。

## URL を開く

- ターミナルでは、ターミナル自身の方法で開きます。URL のクリックで開けます（iTerm2・WezTerm・Ghostty・kitty など。キーで選んで開ける物もあります）。
- kisui-terminal では、画面の URL をクリック（`Cmd`/`Ctrl` + クリック）すると、手元のマシンの既定のブラウザで開きます。リモート（ssh）のマシンのターミナルに出た `localhost` の URL は、kisui-terminal が ssh の上でポートを中継し（`kisui relay`）、その先で開きます。kisui-terminal のマニュアルを見てください。
- [差分モード](review.md)の `Space v o` は、PR を外部ブラウザで開きます。`shj` を kisui-terminal のペインで動かしているときは、SSH 先でも、kisui-terminal が手元のマシンのブラウザで開きます。それ以外では、Linux は `xdg-open`、macOS は `open` で開き、SSH 先では開かずに URL をコピーします。開けなかったときもコピーします。
