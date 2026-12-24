# リリースの流れ

shijimi-editor（`shj`）は、同じリポジトリの kisui-terminal と**一緒に**リリースします。kisui-terminal の nightly（`nightly.yml`）と安定版（`release.yml`）が、同じコミットから `shj` も npm と `shj` だけの GitHub Release に出します。`shj` だけを出すワークフローはありません。起動のしかたと、出すコミットの決め方は、[docs/releasing.md](../../../docs/releasing.md) にあります。

`shj` の版は、kisui-terminal の版とは別です（`ui/internal/buildinfo/VERSION`）。kisui-terminal の版より進んでいて、npm では版を戻せないためです。

`shj` の中身（`apps/editor/`・`cmd/shj`・`cmd/shijimi`・`go.mod`・`go.sum`）が前に出したものから変わっていなければ、`shj` は出しません。kisui-terminal だけが出ます。

## 名前

`v<版>`・`nightly`・`release` という名前は kisui-terminal のものか、紛らわしいので、shj のものには名前を付けます。

| もの | 名前 |
| --- | --- |
| 安定版のタグと Release | `shj-v<版>` |
| 最新のリリースを指すブランチ | `shj-release` |
| nightly の pre-release とタグ | `shj-nightly` |
| npm のパッケージ | `shijimi-editor`・`shijimi-editor-nightly`・`shijimi-editor-<os>-<cpu>`（mm1995tk/shijimi-editor から出していたときと同じ） |

shj の Release には、GitHub の「Latest」の印を付けません。kisui-terminal の自動更新が `releases/latest` を見るためです。

## npm の Trusted Publisher

npm への publish は Trusted Publishing（OIDC）で認証します。npm が見るのは、publish するジョブを書いたファイルではなく、**呼ぶ側のワークフロー**の名前です。どれもリポジトリは `mm1995tk/kisui-terminal`、許す操作は `npm publish` です。

| パッケージ | ワークフロー |
| --- | --- |
| `shijimi-editor-nightly` | `nightly.yml` |
| `shijimi-editor` | `release.yml` |
| `shijimi-editor-linux-x64`・`shijimi-editor-linux-arm64`・`shijimi-editor-darwin-arm64` | 両方 |

登録は npm のアカウントの持ち主が、npm のサイトか `npm trust github` でします。登録してから 2 日以内に 1 度 publish しないと、その登録は無効になります。`nightly.yml` の登録は最初の nightly の直前に、`release.yml` の登録は最初の安定版の直前にします。登録が無い間は、publish のジョブだけが落ちます。登録した後、そのジョブだけを再実行すれば、残りを publish できます。

## 最初の 1 回

1. 前のリリースのタグ `shj-v0.13.0` を打つ。元の `v0.13.0` のコミットに当たる、このリポジトリの履歴のコミットに付ける。`release.yml` は、このタグからの差分で、`shj` を出すかと変更の一覧を決める。タグが無ければ、何も push せずに止まる。

   ```sh
   git tag shj-v0.13.0 "$(git log --format=%H --grep='Original-commit: mm1995tk/shijimi-editor@134b5282d042095fc042c1065db9874a9e63f206' origin/main)"
   git push origin shj-v0.13.0
   ```

2. npm の Trusted Publisher を登録する（上の節）。
3. 最初の安定版と一緒に、入れ方の案内（README・マニュアル・ホームページ）を、このリポジトリのものに変える。

## 桁の決め方（入力 `shj_bump`）

0.x の間と 1.0.0 以降では、決まりを分けます。今は 0.x の間の決まりだけを決めています。

### 0.x の間

- major は上げません。0.x から 1.0.0 に上げるのは、人が `release.yml` を `shj_bump=major` で手で起動して決めます。
- minor：破壊的な変更がある、または利用者から見える機能が増えた（コマンド・オプション・設定・テーマ・モードなど）。
- patch：`shj` の動きか npm のパッケージの中身が変わり、minor に当たらない変更（バグ修正・性能・`go.mod` の依存の更新・`README.md` の変更）。

破壊的な変更（設定のキーの改名・既定のキー割り当ての変更・コマンドの削除など、利用者が何かを変えないと今までどおり動かない変更）の PR には、マージの前に `breaking` ラベルを付けます。0.x の間は、このラベルの付いた PR があれば minor にします。

### 1.0.0 にする条件

1.0.0 は使えないので（誤って出して取り消した版で、npm では同じ版を二度と出せない）、0.x の次の major は 1.1.0 になります。`release.yml` が自動でそうします。この文書では、それも「1.0.0」と呼びます。

次の 3 つを全部満たしたら、release-gate は「1.0.0 にする判断」という Issue を立てて知らせます（同じ題の Issue が開いていれば立てません）。1.0.0 を出すのは、人が `release.yml` を `shj_bump=major` で手で起動して決めます。

1. 作り終わり：GUI 版の親 Issue mm1995tk/shijimi-editor#271 が閉じている。
2. 壊さなくなった：`breaking` ラベルの付いた PR が、30 日間 main にマージされていない。
3. 試し終わり：1 と 2 を両方満たした日より後に publish した nightly が、publish から 14 日以上たっている。その nightly のコミットまでの変更が原因の `bug` Issue が開いていない。

### 1.0.0 以降

まだ決めていません。1.0.0 を出すと決めたときに、この節と、release-gate の決まりを書きます。それまでに 1.0.0 以降の版が出ていたら、release-gate は桁を決めずに止まります。

## 安定版でワークフローがすること

`release.yml` が、`ref` のコミットで kisui-terminal の版と一緒に `VERSION` を上げ、1 つのコミットにします。そのコミットにタグ `v<版>` と `shj-v<版>` を打ち、main に取り込み、main・2 つのタグ・`shj-release` ブランチを一緒に push します。

そのあと `shijimi-editor-release.yml` を呼びます。

1. GitHub Release `shj-v<版>` を作ります。説明は、前のリリースのタグからの、`shj` を変えたコミットの題の一覧です。
2. OS と CPU ごとの `shj` をビルドし、npm に publish し、GitHub Release にも `shj-<os>-<cpu>` として置きます。

## nightly でワークフローがすること

`nightly.yml` が、診断を終えたコミットを渡して `shijimi-editor-nightly.yml` を呼びます。

1. 版 `X.Y.Z-nightly.<yyyymmdd>.<sha>` を決めます。`X.Y.Z` は `VERSION` の版（まだ出ていない次の版ではなく、今の版）、日付はコミットの日付（UTC）、`<sha>` は短い形です。`VERSION` は書き換えず、`shj-vX.Y.Z` のタグも打ちません。
2. pre-release `shj-nightly` の本文の `Commit: <sha>` を読み、そこから `shj` の中身が変わっていなければ、何もせずに成功します（`nightly.yml` の `force` を `true` にすると作り直します）。
3. OS と CPU ごとの `shj-nightly` をビルドし、npm に publish します。`shijimi-editor-<os>-<cpu>` は安定版と共有なので `--tag nightly` で publish し、`latest` は動かしません。`shijimi-editor-nightly` は nightly 専用なので `--tag latest` で publish し、`npm install -g shijimi-editor-nightly` が毎回の nightly の版を入れるようにします。
4. pre-release `shj-nightly` を作り直します（タグ `shj-nightly` をそのコミットに付け直し、`shj-nightly-<os>-<cpu>` を assets に置き、本文に版・コミット・日付を書きます）。

nightly 版は安定版と同じプログラムで、ビルド時の `-X …/ui/internal/buildinfo.Channel=nightly` だけが違います。バイナリ名は `shj-nightly`（`shijimi-nightly` も）、設定は `~/.config/shijimi-editor-nightly/`、ソケットのディレクトリも別なので、安定版と並べて入れられます。設定の `[experimental]` の既定値は nightly 版だけ `true` です。Nix では `nix build .#shijimi-editor-nightly` で作ります。

## 止める

`shj` だけの配布を止めるには、`nightly.yml` と `release.yml` の `shj` のジョブを外します。npm の版と `shj-nightly` の pre-release は残るので、pre-release を消すなら `gh release delete shj-nightly --cleanup-tag` で消します。
