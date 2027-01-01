# Storybook（Window の画面の部品を 1 つずつ見る）

Window の画面（`desktop/src/`）の Solid の部品を、Tauri も kisui serve も無しに、ふつうのブラウザで 1 つずつ出す。#314 で入れた（親は #312）。
見本だけの作り直しは作らない。アプリと同じ部品・CSS・字・翻訳の表を読み、外への頼み（Tauri の native 側・kisui serve・記録）と見本のデータだけを差し替える。

## 動かす

リポジトリの根で、Nix の devShell から動かす（`desktop/` に `cd` しない）。

```sh
npm ci                     # 最初と、package-lock.json が変わったとき
npm run storybook          # 開発用のサーバー（http://localhost:6006）。ブラウザは自分で開く
npm run build-storybook    # 静的なビルド（storybook-static/。git には入れない）
```

`storybook-static/` は静的なファイルだけなので、静的なファイルを出す HTTP サーバー（例：`python3 -m http.server -d storybook-static`）で出して開ける。
`vite.config.ts` の `server`・`root`・`build` は Storybook が自分の値に置き換えるので、`tauri dev` の固定ポート（1420）は使わず、`tauri dev` と同時に動かせる。

上の道具の「Language」（地球のアイコン）で、英語と日本語を切り替える。切り替えると story を作り直し、文を引き直す
（アプリでは、言語は起動のときに 1 度だけ決まる。`desktop/src/i18n/` と 各 App の画面のコードの `i18n/`）。

## 設定の置き場

| ファイル                 | 持つもの                                                                                                                                                                      |
| ------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `.storybook/main.ts`     | 使う連携（`storybook-solidjs-vite`）、stories の場所（`desktop/src/` と、`apps/` の App の `*.stories.tsx`）、送信をやめる設定                                                 |
| `.storybook/preview.tsx` | アプリと同じ色（`ui-kit/styles/theme.css`・`ui-kit/styles/tokens.css`）と字（`ui-kit/styles/fonts.ts`）を読む。言語の切り替えと、外観（Appearance。ライト・ダーク）の切り替え |
| `.storybook/preview.css` | story を出す枠の地と字（メインウィンドウと同じく、`tokens.css` の役割で決める）。後ろには、アプリが敷く画像を出す                                                             |

Vite の設定は、根の `vite.config.ts` をそのまま読む（Solid の変換と、`@fontsource` の woff を落とす処理がアプリと同じになる）。
アドオンは足していない。Storybook 10 の本体に、Controls・Actions・道具（言語と外観の切り替えに使う）・表示幅の切り替えが入っている。

## stories を足す

- stories は、出す部品の隣に `部品の名前.stories.tsx` で置く（[frontend-structure.md](frontend-structure.md) の「部品をどこに置くか」）。
- `title` は `desktop/src/views/` からの置き場に合わせる（例：`components/InlineInput`、`modules/clipboard-history/HistoryPanel`、`modules/closing/CloseCard`）。
- 書き方は CSF 3（`Meta`・`StoryObj` は `storybook-solidjs-vite` から）。押した・閉じたなどの呼び出しは `storybook/test` の `fn()` で受け、Actions に出す。
- 画面の文は、ほかのコードと同じく表のキーで引く（`T("…")`）。言語を切り替えたあとに引き直すよう、`T` は `args` に直に書かず、`render` の中で呼ぶ（`InlineInput.stories.tsx` の `WithError`）。
- 見本のデータを複数の stories で使うときは、stories の隣に普通のファイルで置く（例：`views/modules/clipboard-history/historyFixtures.ts`）。`*.stories.tsx` から名前付きで書き出したものは、Storybook が story として読んでしまう。
- Dialog の部品（`ModalCard` を使うもの）は、アプリで入れている組み合わせのまま出す（`HistoryPanel.stories.tsx` は、メインウィンドウと同じく `ModalCard` に入れる）。
- 字（children）や `label` のように、翻訳の表から引く必須の引数がある部品は、`Meta<typeof 部品>` ではなく、その引数を外した型（`Omit<ComponentProps<typeof 部品>, "children">`）で `Meta` を書き、`render` の中で `T` を呼んで渡す（`Button.stories.tsx`）。
- デザインシステムの部品（`ui-kit/components/`）と共通の値（`ui-kit/styles/`）の stories は、[design-system.md](design-system.md) の使い方の決まりと同じ状態・組み合わせを出す。決まりを変えたら stories も変える。

今ある stories：

| story                                                               | 出すもの                                                                                                                                                                                                                                                                                                                                                | 差し替えたもの                                                                                                                        |
| ------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| `ui-kit/styles/Tokens.stories.tsx`                                  | 共通の値（色・状態・余白・字・角）。名前・値・説明は `tokens.css` から読む                                                                                                                                                                                                                                                                              | —                                                                                                                                     |
| `ui-kit/components/button/Button.stories.tsx`                       | ボタン（普通・主・無効・処理中・フォーカス・やめると主の並び）                                                                                                                                                                                                                                                                                          | 押した（`fn()`）                                                                                                                      |
| `ui-kit/components/card/Card.stories.tsx`                           | Dialog の枠 `ModalCard`（既定・`focusSelf`・幅と `closeOnOutside`）                                                                                                                                                                                                                                                                                     | 閉じる（`fn()`）                                                                                                                      |
| `apps/browser/ui/views/UrlBar.stories.tsx`                | URL バー（ふだん・ssh 先の localhost のページ・開けない URL を打ったとき）                                                                                                                                                                                                                                                                              |
| `apps/browser/ui/views/PageAskBar.stories.tsx`            | ページの問いの帯（`confirm()`・`alert()`・`prompt()`・2 つ目からの問い・長い文）                                                                                                                                                                                                                                                                        |
| `apps/browser/ui/views/NewTabPage.stories.tsx`            | 新しいタブのページ（ふだん・開けない URL を打ったとき）                                                                                                                                                                                                                                                                                                 |
| `ui-kit/components/input/InlineInput.stories.tsx`                   | その場の入力欄（名前あり・空・理由を出したとき）                                                                                                                                                                                                                                                                                                        | 決めた・やめた（`fn()`）                                                                                                              |
| `views/main-window/sidebar/workspaces/TabRow.stories.tsx`              | サイドバーのタブの行（いちばん狭い幅と元の幅。印がいくつも付いた行・種類の違う Pane を並べた Tab の行）                                                                                                                                                                                                                                                 | 押しても何もしない                                                                                                                    |
| `views/main-window/sidebar/CloseAsk.stories.tsx`                       | サイドバーの行の中で、閉じてよいかを聞くところ                                                                                                                                                                                                                                                                                                          | `y` / `n` で答えると消え、✕ でまた聞く                                                                                                |
| `views/modules/closing/CloseCard.stories.tsx`                          | ワークスペース・タブ・ペインを閉じる確認の Dialog                                                                                                                                                                                                                                                                                                       | 決めた・やめた（`fn()`）                                                                                                              |
| `views/modules/pane-head/PaneHead.stories.tsx`                         | Pane の上の端の帯。マシンの色すべて・長い名前・狭い Pane・マシンの無い Pane                                                                                                                                                                                                                                                                             | —                                                                                                                                     |
| `views/main-window/sidebar/EditorSide.stories.tsx`                     | shj がサイドバーに出すファイルツリーと変更の一覧。サイドバーと Pane の並びも見える                                                                                                                                                                                                                                                                      | 項目を押すと選び、フォルダなら開け閉めする                                                                                            |
| `views/main-window/sidebar/SideHead.stories.tsx`                       | サイドバーに出ているものが、どの Pane のものかの見出し。分け方・マシン・長い名前・出さないとき                                                                                                                                                                                                                                                          |
| `views/main-window/sidebar/switcher/WorkspaceSwitcher.stories.tsx`     | Workspace switcher（リーダーの `t`・`w`・サイドバーを閉じているとき・タブが多いとき。下のボタンでキーを送って動かせる）                                                                                                                                                                                                                                 | 行と操作の結果は見本のデータ（アプリでは `features/workspaces/`）。Window の割り付け・サイドバー・開け閉め（`createSwitching`）は本物 |
| `views/main-window/dialogs/workspaces/WorkspaceKindPicker.stories.tsx` | ワークスペースの種類（ターミナル・ブラウザ）を選ぶ Dialog                                                                                                                                                                                                                                                                                               | 選んだ・やめた（`fn()`）                                                                                                              |
| `views/main-window/dialogs/sessions/InstallCard.stories.tsx`           | kisui を入れるかの確認の Dialog（初めて・失敗のあと）                                                                                                                                                                                                                                                                                                   | 入れる・入れない（`fn()`）                                                                                                            |
| `views/main-window/dialogs/sessions/MachineDialog.stories.tsx`         | マシンのダイアログ（並び・名前をその場で変えている・断られたとき）                                                                                                                                                                                                                                                                                      | 行は見本のデータ（アプリでは `machineList.ts` が作る）。操作は `fn()`                                                                 |
| `views/main-window/dialogs/settings/SettingsDialog.stories.tsx`        | 設定の Dialog（ふだん・再起動がいるとき・断られたとき）と、その Shortcut の Dialog                                                                                                                                                                                                                                                                      | 設定ファイルの値は見本のデータ（`settingsSample.ts`。アプリでは `features/settings/`）。変えると、その場で替わる                      |
| `views/main-window/dialogs/file-transfer/TransferDialog.stories.tsx`   | ファイルの転送を許すかを聞く Dialog（手元のファイルを読む頼み：少ない・多い・ディレクトリと長いパス。手元に書く頼み）                                                                                                                                                                                                                                   | 聞く中身は見本のデータ（聞く仕組みは本物の `askTransfer`）                                                                            |
| `views/main-window/notifications/UpdateBar.stories.tsx`                | 新しい版の知らせ（ある・入れ替え中・失敗）                                                                                                                                                                                                                                                                                                              | native 側への頼み `UpdatesOs`（持ち物は本物の `createUpdates`）                                                                              |
| `views/modules/clipboard-history/HistoryPanel.stories.tsx`             | 履歴の一覧（一覧・貼る欄あり・空・読み込み中・読めない）                                                                                                                                                                                                                                                                                                | 履歴を読む頼み `ListClipboardHistory`                                                                                                 |
| `views/clipboard-window/page.stories.tsx`                              | kisui-terminal の外から開く履歴の Window                                                                                                                                                                                                                                                                                                                | native 側への頼み `ClipboardPopupOs`、`ListClipboardHistory`                                                                                 |
| `views/main-window/sidebar/PaneBorder.stories.tsx`                     | サイドバーの段の境目（変える前・変えた後・並べて）。アプリと同じ CSS                                                                                                                                                                                                                                                                                    | —                                                                                                                                     |
| `apps/db-client/ui/views/DbElevateDialog.stories.tsx`            | DB の権限を強める Dialog（ふだん・読み込み中・強めている行・断られたとき）                                                                                                                                                                                                                                                                              | 強める・やめる（`fn()`）                                                                                                              |
| `apps/db-client/ui/views/tree/DbTree.stories.tsx`                | DB のタブの木（既定のスキーマのテーブル・既定のスキーマが無い接続の 2 段・既定のスキーマを選ぶ一覧）                                                                                                                                                                                                                                                    | 一覧（`db.schema` の答え）は見本のデータ。操作は `fn()`、選んだスキーマは story の中で持つ                                            |
| `views/main-window/content/FloatingPane.stories.tsx`                   | 並びの上に浮かせた Pane（浮いている・右端に隠した・ペインの Dialog で浮かせる前と後）。帯と角をつかんで動かせる                                                                                                                                                                                                                                         |
| `views/main-window/content/proxy/ProxyPanel.stories.tsx`               | プロキシのパネル（要求・応答・書き換える・止めている要求・狭い幅）。`…Narrowest` の stories は、パネルのいちばん狭い幅（280px）で英語と日本語（`…Ja`）を出し、出したあとに並び（`PanelBar.tsx`）がはみ出さない・ボタンの字が折れない・説明が細かく折り返さないことを確かめる（`play`。崩れていれば Storybook の Interactions とコンソールに失敗が出る） | 通信の一覧と中身は見本のデータ。操作は何もしない関数                                                                                  |
| `apps/editor/gui/frontend/views/EditorView.stories.tsx`             | エディタの画面（本文・2 分割・差分の左右と 1 つ・木・Markdown のプレビュー・ポップアップごと）。本文は、矢印・Ctrl+D・Ctrl+U・字のキーで動く                                                                                                                                                                                                            | shj の代わりの `AppPort`（`fakeEditor.ts`。返事は 100ms 遅らせる）と、見本の画面（`editorScenes.ts`）                                 |

## 外への頼みを差し替える

部品は、外（Tauri の native 側・kisui serve・webview の記録）への頼みを、機能の近くのインターフェースでしか知らない
（[frontend-structure.md](frontend-structure.md) の「依存の向き」）。stories は、`infrastructure/` の本物を読まず、同じ形の偽物を渡す。

- props で受け取る部品には、偽物を `args` に渡す。例：`HistoryPanel` の `list` に、決まった履歴を返す関数（`historyFixtures.ts` の `listOf`）、
  `ClipboardWindowPage` の `os` に、何もしない `onShown` と `fn()` の `dismiss`・`copy`。
- 読み込み中・失敗は、答えない Promise・失敗する Promise を渡して出す（`HistoryPanel` の `Loading`・`Failed`）。
- 文脈（`usePorts()`）で受け取る奥の部品は、`views/ports.ts` の `PortsContext.Provider` で、偽の `Ports` を渡して包む。テストと同じく、要る頼みだけを持つ偽物でよい。
- stories からも `infrastructure/tauri/`・`infrastructure/storage/` は読まない（`oxlint.config.ts` の規則が止める）。

## 使っている版と、確かめたこと

2026-11-18 に、リポジトリの版（Solid 1.9.17、Vite 8.3.4、vite-plugin-solid 2.11.14、TypeScript 7.0.2）で確かめた。

| パッケージ               | 版     | 備考                                                                                |
| ------------------------ | ------ | ----------------------------------------------------------------------------------- |
| `storybook`              | 10.6.7 | 本体。Vite 8 に対応（`@storybook/builder-vite` 10.6.7 の peer は Vite 5〜8）        |
| `storybook-solidjs-vite` | 10.7.4 | Solid の連携（コミュニティの保守）。peer は Solid 1.8 以上、Vite 5〜8、Storybook 10 |

- `npm run storybook` で起動し、headless の Chromium で story を開いて、部品が出ること、上の道具で言語を切り替えると Dialog の文が英語と日本語で入れ替わることを確かめた。
- `npm run build-storybook` が通り、`storybook-static/` を HTTP で出して、3 つの stories を英語・日本語で開き、アプリと同じ色・IBM Plex Sans JP・JetBrains Mono で出ることを画像で確かめた。
- `tsc --noEmit`（`npm run build` の型の検査）は、stories と `.storybook/` も見る。
- `storybook-solidjs-vite` は TypeScript 6（`@typescript/typescript6` が入れる `@typescript/old`）に頼る。これも `tsc` という名前のコマンドを持ち、`node_modules/.bin/tsc` が TypeScript 6 を指すことがある。そこで `package.json` の型の検査（`build`・`test`・`typecheck:extension`）は、`node node_modules/typescript/bin/tsc` と書いて、リポジトリの TypeScript 7 を使う。`npx tsc` は TypeScript 6 になることがあるので使わない。
- 静的なビルドのとき、`storybook-solidjs-vite` の中の Solid 2 向けの分岐（`solid.merge`）に「import が無い」の警告が出る。Solid 1 では通らない分岐なので、動きには関わらない。
