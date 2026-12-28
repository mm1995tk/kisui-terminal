# リリースの流れ

kisui-terminal のリリースは、同じコミットの shijimi-editor（shj）も一緒に出します。GitHub の Release は 1 つで、説明の中を 2 つのアプリに分けます。shj は npm にも出します。版は別です。shj の版と npm のことは [apps/editor/docs/releasing.md](../apps/editor/docs/releasing.md) にあります。リリースは、開発の VM の release-gate（`AGENTS.md` の「リリース」）が、診断を終えた main のコミットを入力 `ref` で渡して起動します。安定版は週に 1 回、nightly 版と Firefox の拡張機能は毎日です。人が起動してもかまいませんが、`ref` は `diagnosed` ブランチ（release-gate が診断を終えた位置）の上のコミットに限り、それ以外はワークフローが止めます。診断の前のコミットを急いで出したいときは、release-gate の朝を回します（診断してから出ます）。

## 版

- 版は `ui/gui/src-tauri/Cargo.toml` の `version` です。0.x の間は、利用者から見える機能が増えたか破壊的な変更があれば minor、それ以外は patch を上げます。
- 版は PR では上げません。Actions の「リリース」（`release.yml`）が、入力 `bump`（`patch`・`minor`・`major`）の桁を上げます（`gh workflow run release.yml --ref main -f bump=<桁> -f shj_bump=<桁> -f ref=<コミット>`）。`ref` のコミットの `Cargo.toml` の `version` と `Cargo.lock` の kisui-terminal の行を書き換えたコミットを作ってタグ `v<版>` を打ち、そのコミットを main に取り込んで（`ref` が main の先頭なら早送り、main が進んでいればマージのコミット）、main とタグを一緒に push します。上げた版のタグがもうあれば止まります。
- 入力 `shj_bump` は、一緒に出す shj の版の桁です。kisui-terminal の `bump` とは別に、shj の変更だけを見て決めます（決め方は [apps/editor/docs/releasing.md](../apps/editor/docs/releasing.md) の「桁の決め方」）。shj が前のリリースから変わっていなければ使いません。
- ワークフロー全体を再実行すると、版をもう 1 つ上げます。ビルドが落ちたときは、落ちたジョブだけを再実行します。
- Release のタグは `v<版>` で、GitHub の「Latest」の印が付きます。

## Release の説明

- 「変わったこと」は、変更の PR が `release-notes/` に足したファイルから、ワークフローが作ります（`scripts/release-notes.mjs`）。リリースのときに書くものはありません。書き方と、書かなくてよいときは [release-notes/README.md](../release-notes/README.md) にあります。
- 数える始まりは、安定版では Latest の Release のタグ、nightly では前の nightly のコミットです。ファイルの無い変更は、「ほかの変更」にコミットの題が並びます。100 件を超えると並べず、差分へのリンクだけにします。
- 次の安定版（v0.2.0 の次）だけは、`release-notes/` を始める前の変更がほとんどなので、出した後に「変わったこと」を人かエージェントが書き直します（`gh release edit v<版> --notes-file <ファイル>`）。

## 同梱する shj

- 同梱する shj は、kisui-terminal と同じコミットの `apps/editor/` から作ります。同じコミットなので、kisui と必ず同じ版の取り決めで動きます。
- Nix では flake の `shijimi-editor`（nightly 版は `shijimi-editor-nightly`）、リリースのワークフローでは `apps/editor/packaging/build-shj.sh` が作ります。
- 出る版は `apps/editor/internal/buildinfo/VERSION` の版に、kisui-terminal のコミットを付けたものです（例：`v0.13.0 (abc1234)`）。Release の説明にも、その版（コミットの前まで）を書きます。

## 上がるもの（`build.yml`）

macOS（Apple シリコン、aarch64-apple-darwin）の Apple の署名の無い（ad-hoc 署名だけの）`.dmg`、`.app.tar.gz` とその `.sig`、リモートに入れる `kisui-<os>-<cpu>` と `shj-<os>-<cpu>`（Linux の x64・arm64 と macOS の arm64）、`SHA256SUMS`、`latest.json`。ビルドと Release への upload は `build.yml`（`release.yml` と `nightly.yml` から呼ぶ）です。ssh 先への kisui と shj の取得（`ui/gui/shell/src/install.rs`）は、この Release から取ります。macOS の Intel（x86_64）はサポートしないので、アプリもリモート用の `kisui-darwin-x64`・`shj-darwin-x64` も作りません。

- Linux のアプリ（AppImage）は作りません。kisui-terminal は macOS だけをサポートします。v0.2.0 までは `linux-appimage.yml` が AppImage を足していましたが、やめました。Linux の Nix のビルドは CI のテスト（`nix flake check`）のために残しています。

- 自動更新の確認先（Tauri の updater の `endpoints`）は `https://github.com/mm1995tk/kisui-terminal/releases/latest/download/latest.json` です。Latest の印は `build.yml` が付けます。pre-release の nightly も Latest になりません。
- 署名鍵と 1Password のサービスアカウントは `build.yml` の冒頭に書いてあります。Secret `OP_SERVICE_ACCOUNT_TOKEN_RELEASE` がこのリポジトリに要ります。
- 古い版を出し直しても、`releases/latest` は版の大小ではなく一番新しく作った Release を指します。出し直しは、最新の版でだけ行います。

## nightly 版

- release-gate が毎日、診断を終えた main のコミットを入力 `ref` で渡して `nightly.yml` を起動し、pre-release `nightly`（毎回作り直します）に、`kisui-terminal-nightly` の `.dmg`（macOS の Apple シリコンだけ。nightly の AppImage は作りません）・`latest.json`、`kisui-nightly-<os>-<cpu>` と `shj-nightly-<os>-<cpu>`、`SHA256SUMS` を置きます。
- 版は `<Cargo.toml の version>-nightly.<yyyymmdd>.g<sha>` です（sha の前の `g` は、sha が数字だけで 0 から始まっても semver になるようにするため）。同梱する shj は、同じコミットから作った `shj-nightly` です。shj の nightly の npm も、同じ `nightly.yml` が出します。
- 前の nightly は、説明の `Commit:` の行で見分けます。`Previous:` は、そのもう 1 つ前です（同じコミットを作り直すとき、「変わったこと」をそこから数えます）。説明を手で直すときも、この 2 行は変えません。
- 前の nightly から出すコミットが変わらなければ何もしません（`gh workflow run nightly.yml -f ref=<今の nightly のコミット> -f force=true` で作り直せます）。
- nightly 版の自動更新の確認先は `https://github.com/mm1995tk/kisui-terminal/releases/download/nightly/latest.json` です（`ui/gui/src-tauri/tauri.nightly.conf.json`）。

## shijimi-editor のリポジトリにあった頃の版からの移行

kisui-terminal は 2026-11-07 に shijimi-editor のリポジトリから分かれました（shijimi-editor の #600）。それより前の nightly（shijimi-editor の pre-release `kisui-terminal-nightly`）を見ている kisui-terminal-nightly には、新しい nightly が届きません。そのときの確認先に、このリポジトリの nightly を指す `latest.json` を 1 度置けば移れます（Tauri の updater は `latest.json` の `url` をそのまま取るため）。安定版はまだ出していなかったので、移行はありません。

## 止める・変える

- nightly を止めるには、Actions の「nightly 版を配る」（`nightly.yml`）を無効にします（`gh workflow disable nightly.yml`）。pre-release は残るので、消すなら `gh release delete nightly --cleanup-tag` で消します。
