# リリースの流れ

shijimi-editor（`shj`）は、同じリポジトリの kisui-terminal とは別の版・別のタイミングでリリースします。kisui-terminal に同梱する `shj` は、kisui-terminal のリリースが自分のコミットから作るもので、ここのリリースとは別です（[docs/releasing.md](../../../docs/releasing.md)）。

リリースは、開発の VM の release-gate（リポジトリの `AGENTS.md` の「リリース」）が、診断を終えた main のコミットを入力 `ref` で渡して起動します。安定版は、main の最新ではなく、**nightly 版として 3 日以上配ったコミット**から作ります。main に入った変更は、まず nightly で試されます。

## 名前

`v<版>`・`nightly`・`release` という名前は kisui-terminal のものか、紛らわしいので、shj のものには名前を付けます。

| もの | 名前 |
| --- | --- |
| 安定版のタグと Release | `shj-v<版>` |
| 最新のリリースを指すブランチ | `shj-release` |
| nightly の pre-release とタグ | `shj-nightly` |
| npm のパッケージ | `shijimi-editor`・`shijimi-editor-nightly`・`shijimi-editor-<os>-<cpu>`（前と同じ） |

shj の Release には、GitHub の「Latest」の印を付けません。kisui-terminal の自動更新が `releases/latest` を見るためです。

## 最初の 1 回

リリースと nightly は、まだ始めていません。元のリポジトリ mm1995tk/shijimi-editor から移して最初に出す前に、次のことを順にします。2 のタグが無い間は、どちらのワークフローも止まります。

1. npm で、Trusted Publisher にこのリポジトリのワークフローを登録する。
   - `shijimi-editor`：`shijimi-editor-release.yml`
   - `shijimi-editor-nightly`：`shijimi-editor-nightly.yml`
   - `shijimi-editor-linux-x64`・`shijimi-editor-linux-arm64`・`shijimi-editor-darwin-arm64`：両方
2. 前のリリースのタグ `shj-v0.13.0` を打つ。元の `v0.13.0` のコミットに当たる、このリポジトリの履歴のコミットに付ける（そのコミットのメッセージの `Original-commit:` が、元の `v0.13.0` のコミット 134b5282d042095fc042c1065db9874a9e63f206 を指す）。`shijimi-editor-release.yml` は、このタグからの差分で変更の一覧を作る。

   ```sh
   git tag shj-v0.13.0 "$(git log --format=%H --grep='Original-commit: mm1995tk/shijimi-editor@134b5282d042095fc042c1065db9874a9e63f206' origin/main)"
   git push origin shj-v0.13.0
   ```

3. `AGENTS.md` の「リリース」の「まだ始めていないリリース」から、nightly を上の一覧に移す。release-gate が毎日起動するようになる。元のリポジトリの nightly は止める（同じ npm のパッケージに出すため）。
4. 安定版は、`go.mod` の Go が正式版（rc でない版）になってから、同じように上の一覧に移す。

## 安定版を出すか決める

- リリースするコミット（候補）と上げる桁を決めて、`gh workflow run shijimi-editor-release.yml --ref main -f bump=<桁> -f ref=<候補のコミット>` を起動します。
- バージョン上げは `shijimi-editor-release.yml` が行います。PR では上げません。

### 前のリリース

前のリリースは、main の `apps/shijimi-editor/ui/internal/buildinfo/VERSION` で決めます（`shj-v<版>`）。タグの並びでは決めません。

### 候補の決め方

1. npm の `shijimi-editor-nightly` の版（`X.Y.Z-nightly.<yyyymmdd>.<sha>`）のうち、publish してから 72 時間以上たったものの中で、一番新しいものを選びます。その `<sha>` のコミットが候補です。mm1995tk/shijimi-editor から出した nightly の `<sha>` は、このリポジトリには無いので数えません。
2. 候補が前のリリースより後のコミットでなければ（前のリリースの子孫でない、または同じ）、何もしません。
3. 次のどれかに当たるときは、その日はリリースしません。次の日に、もう一度候補を選び直します。
   - 候補より後に main に入ったコミットの中に、前のリリースから候補までの変更の不具合を直すものがある。候補には、その不具合が残っているためです。
   - `bug` ラベルの付いた開いている Issue のうち、前のリリースから候補までの変更が原因のものがある。
   - 前のリリースから候補までに、`shj` の動きも npm のパッケージの中身も変わる変更が無い（kisui-terminal の変更・Go のコメントだけ・CI・テスト・`docs/`・`website/manual/`・`flake.lock` の更新だけ）。ただし、前のリリースから 7 日以上たっていて、その間に `flake.lock` が変わっていれば、patch としてリリースします。依存の更新を 1 週間ごとに届けるためです。

### 桁の決め方

0.x の間と 1.0.0 以降では、決まりを分けます。今は 0.x の間の決まりだけを決めています。

#### 0.x の間

- major は上げません。0.x から 1.0.0 に上げるのは、人が `shijimi-editor-release.yml` を手で起動して決めます。
- minor：破壊的な変更がある、または利用者から見える機能が増えた（コマンド・オプション・設定・テーマ・モードなど）。
- patch：`shj` の動きか npm のパッケージの中身が変わり、minor に当たらない変更（バグ修正・性能・`go.mod` の依存の更新・`README.md` の変更）。

破壊的な変更（設定のキーの改名・既定のキー割り当ての変更・コマンドの削除など、利用者が何かを変えないと今までどおり動かない変更）の PR には、マージの前に `breaking` ラベルを付けます。0.x の間は、このラベルの付いた PR があれば minor にします。

#### 1.0.0 にする条件

1.0.0 は使えないので（誤って出して取り消した版で、npm では同じ版を二度と出せない）、0.x の次の major は 1.1.0 になります。`shijimi-editor-release.yml` が自動でそうします。この文書では、それも「1.0.0」と呼びます。

次の 3 つを全部満たしたら、release-gate は「1.0.0 にする判断」という Issue を立てて知らせます（同じ題の Issue が開いていれば立てません）。1.0.0 を出すのは、人が `shijimi-editor-release.yml` を手で起動して決めます。

1. 作り終わり：GUI 版の親 Issue mm1995tk/shijimi-editor#271 が閉じている。
2. 壊さなくなった：`breaking` ラベルの付いた PR が、30 日間 main にマージされていない。
3. 試し終わり：1 と 2 を両方満たした日より後に publish した nightly が、publish から 14 日以上たっている。その nightly のコミットまでの変更が原因の `bug` Issue が開いていない。

#### 1.0.0 以降

まだ決めていません。1.0.0 を出すと決めたときに、この節と、release-gate の決まりを書きます。nightly で試す期間は、0.x の間の 3 日より長い 14 日にするつもりです。それまでに 1.0.0 以降の版が出ていたら、release-gate は桁を決めずに止まります。

## shijimi-editor-release.yml がすること

1. 入力 `ref` のコミット（必須）が、main と `diagnosed` ブランチ（脆弱性診断を終えた位置）の上にあり、前のリリースより後のコミットであることを確かめます。後のジョブがビルドに使うファイルがそのコミットに無ければ、タグを打つ前に止めます。
2. そのコミットの `VERSION` を上げてコミットし、タグ `shj-vX.Y.Z` を打ちます。
3. そのコミットを main にマージします（`ref` が main の最新なら早送り）。main・タグ・`shj-release` ブランチを一緒に push します。main にマージするのは、main の `VERSION` を上げ、次のリリースで `shj-release` ブランチを早送りで進められるようにするためです。
4. GitHub Release を作ります。説明は、前のリリースのタグからの、`apps/shijimi-editor/` を変えたコミットの題の一覧です。
5. OS と CPU ごとの `shj` をビルドし、npm に publish し、GitHub Release にも `shj-<os>-<cpu>` として置きます。

## nightly 版

通常のリリースとは別に、`main` のコミットを nightly 版として配ります（mm1995tk/shijimi-editor#252）。`shj-release` ブランチ・タグ・npm の `latest` の流れは変えません。

- nightly 版は安定版と同じプログラムで、ビルド時の `-X …/ui/internal/buildinfo.Channel=nightly` だけが違います。バイナリ名は `shj-nightly`（`shijimi-nightly` も）、設定は `~/.config/shijimi-editor-nightly/`、ソケットのディレクトリも別なので、安定版と並べて入れられます。設定の `[experimental]` の既定値は nightly 版だけ `true` です。
- Nix：`nix build .#shijimi-editor-nightly`。版は `VERSION` の `X.Y.Z` に `-nightly.<yyyymmdd>.<sha>` を付けたものです（`X.Y.Z` はまだ出ていない次のリリースの番号ではなく、`VERSION` にある今の番号です）。`shj-nightly --version` は `vX.Y.Z-nightly (<sha>)` と出ます。
- npm：`apps/shijimi-editor/packaging/build-shj.sh nightly <shj のフォルダ>` で作った `shj-nightly` を、`apps/shijimi-editor/packaging/npm/pack.sh X.Y.Z-nightly.<yyyymmdd>.<sha> <shj のフォルダ> <出す先>` で tarball にします。本体のパッケージは `shijimi-editor-nightly`（コマンドは `shj-nightly` と `shijimi-nightly`）、OS / CPU ごとのパッケージは名前が安定版と同じ `shijimi-editor-<os>-<cpu>` で、版だけが nightly の版です。
- 毎日ビルドして配るのは `shijimi-editor-nightly.yml`（次の節）です。

### shijimi-editor-nightly.yml がすること

`.github/workflows/shijimi-editor-nightly.yml` は、`workflow_dispatch` で main で動きます。定時の `schedule` は持ちません。毎日、release-gate（`AGENTS.md` の「リリース」）が、診断を終えたコミットを入力 `ref` に渡して起動します（`gh workflow run shijimi-editor-nightly.yml -f ref=<コミット>`）。`ref` は必須です。

1. 入力 `ref` のコミットが main と `diagnosed` ブランチ（release-gate が脆弱性診断を終えた位置）の上にあることを確かめ（無ければ止まります）、そのコミットに移ります。版 `X.Y.Z-nightly.<yyyymmdd>.<sha>` を決めます。`X.Y.Z` は `VERSION` の版、日付はコミットの日付（UTC）、`<sha>` は短い形です。`VERSION` は書き換えず、`shj-vX.Y.Z` のタグも打ちません。
2. pre-release `shj-nightly` の本文の `Commit: <sha>` を読み、そこから `apps/shijimi-editor/` と `go.mod`・`go.sum` が変わっていなければ、何もせずに成功します（`workflow_dispatch` の `force` を `true` にすると、進んでいなくても作り直します）。
3. OS と CPU ごとの `shj-nightly` をビルドし、npm に publish します。`shijimi-editor-<os>-<cpu>` は安定版と共有なので `--tag nightly` で publish し、`latest` は動かしません。`shijimi-editor-nightly` は nightly 専用なので `--tag latest` で publish し、`npm install -g shijimi-editor-nightly` が毎回の nightly の版を入れるようにします。dist-tag `nightly` は `shijimi-editor-nightly` では使いません（`npm dist-tag add` は Trusted Publishing では認証できないため。過去に付いた古い `nightly` タグは `npm dist-tag rm shijimi-editor-nightly nightly` で手で消します）。認証は `shijimi-editor-release.yml` と同じ Trusted Publishing（OIDC）で、npm 側で `shijimi-editor-nightly.yml` を `shijimi-editor-nightly` と `shijimi-editor-<os>-<cpu>` の Trusted Publisher に登録しておく必要があります（`shijimi-editor-release.yml` の登録とは別です）。
4. pre-release `shj-nightly` を作り直します（タグ `shj-nightly` をそのコミットに付け直し、`shj-nightly-<os>-<cpu>` を assets に置き、本文に版・コミット・日付を書きます）。

## 止める・変える

- 手でリリースするときは、Actions の「shijimi-editor のリリース」を main で起動し、桁と `ref` を選びます。`ref` は `diagnosed` ブランチの上のコミットに限ります。診断の前のコミットを急いで出したいときは、release-gate の朝を回します（診断してから出ます）。
- nightly を止めるには、Actions の「shijimi-editor の nightly 版を配る」（`shijimi-editor-nightly.yml`）を無効にします（`gh workflow disable shijimi-editor-nightly.yml`）。npm の `nightly` の dist-tag と pre-release は残るので、消すなら `npm dist-tag rm` と `gh release delete shj-nightly --cleanup-tag` で消します。
