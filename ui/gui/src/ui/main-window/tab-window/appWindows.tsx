// ペインの App の Dialog（リーダーの `a`）の表。どの種類のペインに、どの Dialog があるかを、ここ 1 か所に書く。
// App に Dialog を足すときは、ここに 1 つ足す。リーダーの木・コマンド・案内は、この表を見るだけなので変えない（表に無い種類では、案内に `a` を出さない）。
import type { JSX } from "solid-js";

import { DbWindow } from "#apps/db/ui/DbWindow.tsx";
import { BrowserWindow } from "#apps/browser/ui/BrowserWindow.tsx";
import type { TabKind } from "../../../features/commands/tabWindow.ts";

/** App の Dialog が使う持ち物。 */
export interface AppWindowProps {
  /** 閉じる。refocus なら、閉じたあと、今のペインにキーを向け直す */
  onClose: (refocus: boolean) => void;
  /** DB のタブ */
  db: Parameters<typeof DbWindow>[0]["db"];
  /** マシンの名前 */
  labelOf: (target: string) => string;
  /** マシンにつながっているか */
  connected: (target: string) => boolean;
  /** macOS か */
  mac: boolean;
  /** App がサイドバーに出しているものにキーを向ける */
  onFocusAppSide: () => void;
  /** キーを向けているブラウザのペイン */
  shownBrowserTab: Parameters<typeof BrowserWindow>[0]["shown"];
  /** ブラウザのページに操作を行う（features/commands/run.ts の runBrowserOn） */
  runBrowser: Parameters<typeof BrowserWindow>[0]["run"];
}

const APP_WINDOWS: Partial<
  Record<TabKind, (props: AppWindowProps) => JSX.Element>
> = {
  browser: (props) => (
    <BrowserWindow
      shown={props.shownBrowserTab}
      run={props.runBrowser}
      onClose={props.onClose}
    />
  ),
  db: (props) => (
    <DbWindow
      db={props.db}
      labelOf={props.labelOf}
      connected={props.connected}
      mac={props.mac}
      onFocusTree={props.onFocusAppSide}
      onClose={props.onClose}
    />
  ),
};

/** 種類 kind のペインの App の Dialog。無ければ undefined。 */
export function appWindowOf(
  kind: TabKind | undefined,
): ((props: AppWindowProps) => JSX.Element) | undefined {
  return kind && APP_WINDOWS[kind];
}
