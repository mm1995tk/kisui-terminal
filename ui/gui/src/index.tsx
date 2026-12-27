// 起動と、外への頼みの本物の組み立て。
// 機能（features/）と画面（ui/）は、外（Tauri の殻・webview の記録）への頼みを受け口の形（インターフェース）でしか知らない。
// 本物（infrastructure/）を選んで渡すのは、ここだけ。配置と依存の向きの決まりは docs/design/frontend-structure.md。
import { init } from "coneko-term";
import { render } from "solid-js/web";
import "#ui-kit/styles/theme.css";
import "#ui-kit/styles/tokens.css";
import "#ui-kit/styles/base.css";
import "#ui-kit/styles/focus.css";
import "#ui-kit/styles/fonts.ts";
import { POPUP_LABEL } from "./features/clipboard/history.ts";
import { isDetachedWindowLabel } from "./features/workspaces/detachedWindow.ts";
import { lang, setLang, T } from "./i18n/index.ts";
import { browserStore } from "./infrastructure/storage/localStorage.ts";
import { tauriBrowser } from "./infrastructure/tauri/browser.ts";
import { tauriClipboard } from "./infrastructure/tauri/clipboard.ts";
import { tauriDbConfig } from "./infrastructure/tauri/dbConfig.ts";
import {
  tauriDetachedTab,
  tauriTabRelay,
} from "./infrastructure/tauri/detachedTab.ts";
import { tauriDetachedPage } from "./infrastructure/tauri/detachedPage.ts";
import { tauriRestoreDetached } from "./infrastructure/tauri/restoreDetached.ts";
import {
  tauriDetach,
  tauriDetachedRequest,
} from "./infrastructure/tauri/detach.ts";
import {
  tauriDetachedTerm,
  tauriTermRelay,
} from "./infrastructure/tauri/detachedTerm.ts";
import type { DetachedWindowOs } from "./ui/detached-window/page.tsx";
import {
  tauriDbRelay,
  tauriDetachedDb,
} from "./infrastructure/tauri/detachedDb.ts";
import { tauriExportFile } from "./infrastructure/tauri/export.ts";
import {
  listClipboardHistory,
  tauriClipboardPopup,
} from "./infrastructure/tauri/clipboardHistory.ts";
import { tauriMascot } from "./infrastructure/tauri/mascot.ts";
import { showOsNotification } from "./infrastructure/tauri/notify.ts";
import { openUrlExternally } from "./infrastructure/tauri/openUrl.ts";
import { tauriWorkspaceContext } from "./infrastructure/tauri/workspaceContext.ts";
import { applyScale } from "./infrastructure/tauri/scale.ts";
import { tauriShell } from "./infrastructure/tauri/shell.ts";
import { tauriTransferOs } from "./infrastructure/tauri/transfer.ts";
import { tauriUpdates } from "./infrastructure/tauri/updates.ts";
import {
  configPaneGap,
  uiLanguage,
  windowLabel,
} from "./infrastructure/tauri/window.ts";
import type { Ports } from "./ui/ports.ts";
import { holdKeys } from "./panes/createPaneFocus.ts";
import { DEFAULT_PANE_GAP, setPaneGap } from "./panes/gap.ts";
import { setDialogKeys } from "#ui-kit/components/dialogKeys.ts";
import { PAGE_INSET } from "#apps/browser/ui/overlay.ts";
import { tauriWindowGround } from "./infrastructure/tauri/windowGround.ts";
import { startWindowGround } from "./ui/modules/window-ground/ground.ts";
import {
  onSettingWritten,
  tauriSettings,
} from "./infrastructure/tauri/settings.ts";
import { microphone } from "./infrastructure/audio/microphone.ts";
import { watchTextInputs } from "#ui-kit/components/textInputDefaults.ts";
import { watchWebMenu } from "#ui-kit/components/webMenu.ts";

// dragDropEnabled: false なので、OS からのドロップは WebView に届く。受け付けた欄（TerminalView）が止めなかった
// ドロップは、既定の動き（落とされた URL に画面が置き換わる）にならないよう、ここで断る
for (const type of ["dragover", "drop"]) {
  document.addEventListener(type, (e) => {
    if (e.defaultPrevented) return;
    e.preventDefault();
    const dt = (e as DragEvent).dataTransfer;
    if (dt) dt.dropEffect = "none";
  });
}

// すべての入力欄で、先頭の字の大文字化・自動修正・スペルチェックを切る（#481）
watchTextInputs(document);

// 右クリックで、WebView のメニュー（「再読み込み」など）を出さない。入力欄と、選んである字の上では出す
watchWebMenu(window);

// Dialog を閉じたとき、開いている間にキーを向ける Pane が替わっていたら、今の Pane にキーを向ける
setDialogKeys(holdKeys);

const root = document.getElementById("root")!;

// 画面の言葉は、手元の設定ファイルの `ui-language`（`en` か `ja`。無い・分からない値は英語）。
// 文は表から引くので、文を使う部品（画面の page.tsx など）は、言葉を決めたあとに読み込む。読めなければ英語のまま
try {
  setLang(await uiLanguage());
} catch (e) {
  console.error("could not read ui-language", e);
}
// 文書の言語も合わせる（スクリーンリーダーの読み方・字形の選び方が変わる）
document.documentElement.lang = lang();

// この画面が、どの Window の画面か（Window のラベルで見分ける）
const label = windowLabel();
/** Pane を並べる画面のすき間（設定の [gui.panes] gap）を読んで決める。書いていなければ元の値にし、読めなければ替えない */
async function readPaneGap() {
  try {
    const gap = await configPaneGap();
    setPaneGap(gap ?? DEFAULT_PANE_GAP, document.documentElement);
  } catch (e) {
    console.error("could not read gui.panes.gap", e);
  }
}
if (label !== POPUP_LABEL) {
  await readPaneGap();
  document.documentElement.style.setProperty(
    "--pane-page-inset",
    `${PAGE_INSET}px`,
  );
}
/** Window の地（後ろのデスクトップか画像）を決め、外観（ライト・ダーク）を画面に伝える */
const ground = await startWindowGround(
  tauriWindowGround(label ?? ""),
  label !== POPUP_LABEL,
);
// 設定の画面（Main Window の Cmd+,）で変えたものを、この Window にもすぐ効かせる
if (label !== POPUP_LABEL)
  void onSettingWritten((id) => {
    if (id === "gui.panes.gap") void readPaneGap();
    if (id === "gui.window.image") void ground.reloadImage();
  }).catch((e) => console.error("could not watch the settings", e));
if (label !== undefined && isDetachedWindowLabel(label)) {
  // Detached Window（detached_window.rs。#606）：Main Window から移したタブを 1 つ表示する。出せるのは、内蔵ブラウザの
  // タブのページ（#608）と、Terminal tab（#609）と、Database tab（#611）。ワークスペースとタブの状態と `kisui serve` への接続は Main Window の画面が
  // 持つので、記録（store）も接続（shell）も渡さない。渡すのは、この Window にあるタブについて殻に頼むことだけ
  // （Terminal tab は、Main Window の画面に中継してもらう）
  const os: DetachedWindowOs = {
    // どの中身が、どの場所にあるか（Main Window の画面が渡す）
    tab: tauriDetachedTab(label),
    page: tauriDetachedPage(label),
    db: (tab) => tauriDetachedDb(label, tab),
    request: tauriDetachedRequest(),
    ground,
  };
  try {
    // ターミナル（coneko-term）は wasm を読み終えてから作る。読み込めなければ、Terminal tab は描かない（ページは出せる）
    await init();
    os.term = (tab) => tauriDetachedTerm(label, tab);
  } catch (e) {
    console.error("detached window: cannot load the terminal", e);
  }
  const { DetachedWindowPage } = await import("./ui/detached-window/page.tsx");
  // App を描く部品の登録は 1 か所だけなので、Main Window のものを渡す
  const { APP_VIEWS, newProgram } =
    await import("./ui/main-window/content/apps/registry.tsx");
  render(
    () => (
      <DetachedWindowPage
        os={os}
        appViews={APP_VIEWS}
        newProgram={newProgram}
      />
    ),
    root,
  );
} else if (label === POPUP_LABEL) {
  // kisui-terminal の外から開くクリップボードの履歴の Window（clipboard_popup.rs）。
  // 履歴の一覧だけを出す（ターミナルは使わない）。Window は透明で、カードの丸い角の外は地を塗らない
  document.documentElement.style.background = "transparent";
  // 後ろにリキッドグラスを敷けない OS では、透けない面にする（ui-kit/components/glass.css）
  if (!ground.desktop()) document.documentElement.dataset.ground = "none";
  const { ClipboardUtilityPage } =
    await import("./ui/utilities/clipboard/page.tsx");
  render(
    () => (
      <ClipboardUtilityPage
        os={tauriClipboardPopup}
        list={listClipboardHistory}
        desktop={ground.desktop()}
      />
    ),
    root,
  );
} else {
  // メインウィンドウが外に頼むことの本物
  const ports: Ports = {
    shell: tauriShell,
    termRelay: tauriTermRelay,
    dbRelay: tauriDbRelay,
    tabRelay: tauriTabRelay,
    detach: tauriDetach,
    restoreDetached: tauriRestoreDetached,
    store: browserStore(),
    browser: tauriBrowser,
    clipboard: tauriClipboard,
    clipboardHistory: listClipboardHistory,
    mic: microphone,
    transfer: tauriTransferOs,
    notify: showOsNotification,
    openUrl: openUrlExternally,
    workspaceContext: tauriWorkspaceContext,
    applyScale,
    mascot: tauriMascot,
    updates: tauriUpdates,
    settings: tauriSettings,
    exportFile: tauriExportFile,
    dbConfig: tauriDbConfig,
    ground,
  };
  // ターミナル（coneko-term）は wasm を読み終えてから作る。読み込めないと Dialog が真っ白になるので、理由を出す
  try {
    await init();
    const { MainWindowPage } = await import("./ui/main-window/page.tsx");
    render(() => <MainWindowPage ports={ports} />, root);
  } catch (e) {
    console.error("failed to load coneko-term", e);
    root.textContent = T("boot.error", { error: String(e) });
  }
}
