// App を描く部品の登録。

import { createBrowserApp } from "#apps/browser/ui/BrowserApp.tsx";
import { EditorView } from "#apps/editor/window/ui/EditorView.tsx";
import type { DbTabs } from "#apps/db/features/controller.ts";
import { DbApp } from "#apps/db/ui/DbApp.tsx";
import { newTermLink } from "#apps/terminal/features/link.ts";
import { TerminalView } from "#apps/terminal/ui/TerminalView.tsx";
import { FileView } from "#apps/media/ui/FileView.tsx";
import { VideoView } from "#apps/media/ui/VideoView.tsx";
import type { ProgramApp } from "../../../modules/apps/programView.ts";
import type { FileApps } from "../../../modules/apps/fileApp.ts";
import type { TabApps } from "../../../modules/apps/tabApp.ts";
import type { AppViews } from "../../../modules/apps/view.ts";
import type { WindowEls } from "../../els.ts";

/** 別のプロセスで動く App。名前は、cmd/kisui/main.go の apps と同じにする */
export const APP_VIEWS: AppViews = { editor: EditorView };

/** kisui serve が動かす、ペインのプログラム（ターミナル） */
export const PROGRAM_APP: ProgramApp = {
  create: newTermLink,
  view: TerminalView,
};

/** ファイルのペインを描く部品。種類は、kisui serve が覚えているペインの kind */
export const FILE_APPS: FileApps = {
  video: VideoView,
  image: FileView,
  pdf: FileView,
};

/**
 * Tab に置く App。持ち物（書きかけや結果）は Window が持つので、受け取って部品に渡す。Solid の所有者の中で 1 回だけ呼ぶ。
 * browser は、内蔵ブラウザを使わない設定（[gui.browser] enabled）なら undefined。
 */
export function createTabApps(deps: {
  db: DbTabs;
  browser: Parameters<typeof createBrowserApp>[0] | undefined;
}): {
  apps: TabApps;
  /** 画面の並びが変わるより先に、内蔵ブラウザのページを動かす */
  movePagesAhead: WindowEls["movePagesAhead"];
} {
  const browser = deps.browser && createBrowserApp(deps.browser);
  return {
    apps: {
      db: { view: (props) => <DbApp {...props} db={deps.db} /> },
      browser: browser && {
        view: browser.view,
        layers: ["http"],
        drawsDetached: true,
      },
    },
    movePagesAhead:
      browser && ((preview, change) => void browser.moveAhead(preview, change)),
  };
}
