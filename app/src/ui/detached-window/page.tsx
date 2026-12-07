// Detached Window の画面（#606）。Main Window から移したタブを 1 つ表示する、別の Window の中身。
// 設計は docs/design/detached-window.md。Window を作る・閉じる・前に出すのは Tauri の側（detached_window.rs）。
//
// 今は土台だけで、空の画面を出す。タブの中身は、タブの種類ごとの変更で足す。足すときの決まり：
// - ワークスペースとタブの状態の持ち主は Main Window の画面。この画面は状態を書かない（webview の記録＝localStorage は
//   同じ origin の画面で共有されるので、2 か所から書くと壊れる）。記録の受け口（KeyValueStore）を、この画面に渡さない。
// - `kisui serve` への接続も Main Window の画面が持つ。この画面は Main Window に中継してもらう。
// - 人に聞く Dialog や知らせ（ssh の質問・OS の通知の答え・「閉じる」の頼みなど）は、Main Window の画面だけが受けて処理する。
// - メインウィンドウ（ui/main-window/）と常駐ツール（ui/utilities/）の部品を直に読まない。共に使う部品は ui/modules・ui/components に置く。
import type { JSX } from "solid-js";

/** Detached Window の中身。今は何も出さない（地の色だけ）。 */
export function DetachedWindowPage(): JSX.Element {
  return <main data-screen="detached-window" />;
}
