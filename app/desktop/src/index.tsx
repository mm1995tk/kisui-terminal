// 起動と、外への頼みの本物の組み立て。
// 機能（features/）と画面（views/）は、外（Tauri の native 側・webview の記録）への頼みを受け口の形（インターフェース）でしか知らない。
// 本物（infrastructure/）を選んで渡すのは、ここだけ。配置と依存の向きの決まりは docs/design/frontend-structure.md。
import { init } from "coneko-term";
import { render } from "solid-js/web";
import "#support/ui/styles/theme.css";
import "#support/ui/styles/tokens.css";
import "#support/ui/styles/base.css";
import "#support/ui/styles/focus.css";
import "#support/ui/styles/fonts.ts";
import { POPUP_LABEL } from "./features/clipboard/history.ts";
import { IS_MAC } from "./features/commands/gui_keys.ts";
import { isDetachedWindowLabel } from "./features/workspaces/detached_window.ts";
import { lang, setLang, T } from "./i18n/index.ts";
import { browserStore } from "./infrastructure/storage/local_storage.ts";
import { tauriClipboard } from "./infrastructure/tauri/clipboard.ts";
import {
  tauriDetachedTab,
  tauriTabRelay,
} from "./infrastructure/tauri/detached_tab.ts";
import { tauriRestoreDetached } from "./infrastructure/tauri/restore_detached.ts";
import {
  tauriDetach,
  tauriDetachedReady,
  tauriDetachedRequest,
} from "./infrastructure/tauri/detach.ts";
import {
  tauriDetachedTerm,
  tauriTermRelay,
} from "./infrastructure/tauri/detached_term.ts";
import type { DetachedWindowOs } from "./views/detached_window/page.tsx";
import {
  listClipboardHistory,
  tauriClipboardPopup,
} from "./infrastructure/tauri/clipboard_history.ts";
import { tauriMascot } from "./infrastructure/tauri/mascot.ts";
import { showOsNotification } from "./infrastructure/tauri/notify.ts";
import { openUrlExternally } from "./infrastructure/tauri/open_url.ts";
import { tauriWorkspaceContext } from "./infrastructure/tauri/workspace_context.ts";
import { applyScale } from "./infrastructure/tauri/scale.ts";
import { tauriNative } from "./infrastructure/tauri/native.ts";
import { tauriTransferOs } from "./infrastructure/tauri/transfer.ts";
import { tauriUpdates } from "./infrastructure/tauri/updates.ts";
import {
  configPaneGap,
  editKeysToScreen,
  uiLanguage,
  windowLabel,
} from "./infrastructure/tauri/window.ts";
import {
  setAppStyles,
  tauriDetachedTabApps,
  tauriTabApps,
} from "./registry/os.ts";
import type { Ports } from "./views/ports.ts";
import { holdKeys } from "./panes/create_pane_focus.ts";
import { DEFAULT_PANE_GAP, setPaneGap } from "./panes/gap.ts";
import { setDialogKeys } from "#support/ui/behaviors/dialog_keys.ts";
import { tauriWindowGround } from "./infrastructure/tauri/window_ground.ts";
import { startWindowGround } from "./views/modules/window_ground/ground.ts";
import {
  onSettingWritten,
  tauriSettings,
} from "./infrastructure/tauri/settings.ts";
import { microphone } from "./infrastructure/audio/microphone.ts";
import { watchEditKeys } from "#support/ui/behaviors/edit_keys.ts";
import { watchCtrlAltKeys } from "#support/ui/behaviors/ctrl_alt_keys.ts";
import { watchTextInputs } from "#support/ui/behaviors/text_input_defaults.ts";
import { watchWebMenu } from "#support/ui/behaviors/web_menu.ts";

// 日本語入力がオンの間も、Ctrl+Alt のキーをふつうのキーとして受ける（#983）。ほかの所がキーを受け始める前に付ける
if (IS_MAC) watchCtrlAltKeys(window);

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
// macOS：エディタに打っている間だけ、Edit メニューのキーを、メニューより先に画面が受ける
if (IS_MAC && label !== POPUP_LABEL) watchEditKeys(document, editKeysToScreen);
if (label !== POPUP_LABEL) {
  await readPaneGap();
  setAppStyles(document.documentElement);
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
  // 持つので、記録（store）も接続（shell）も渡さない。渡すのは、この Window にあるタブについて native 側に頼むことだけ
  // （Terminal tab は、Main Window の画面に中継してもらう）
  const os: DetachedWindowOs = {
    // どの中身が、どの場所にあるか（Main Window の画面が渡す）
    tab: tauriDetachedTab(label),
    tabApps: tauriDetachedTabApps(label),
    request: tauriDetachedRequest(),
    ready: tauriDetachedReady,
    ground,
  };
  try {
    // ターミナル（coneko-term）は wasm を読み終えてから作る。読み込めなければ、Terminal tab は描かない（ページは出せる）
    await init();
    os.term = (tab) => tauriDetachedTerm(label, tab);
  } catch (e) {
    console.error("detached window: cannot load the terminal", e);
  }
  const { DetachedWindowPage } =
    await import("./views/detached_window/page.tsx");
  // App を描く部品の登録は 1 か所だけなので、Main Window のものを渡す
  const { APP_VIEWS, PROGRAM_APP } = await import("./registry/views.tsx");
  render(
    () => (
      <DetachedWindowPage os={os} appViews={APP_VIEWS} program={PROGRAM_APP} />
    ),
    root,
  );
} else if (label === POPUP_LABEL) {
  // kisui-terminal の外から開くクリップボードの履歴の Window（clipboard_popup.rs）。
  // 履歴の一覧だけを出す（ターミナルは使わない）。Window は透明で、カードの丸い角の外は地を塗らない
  document.documentElement.style.background = "transparent";
  // 後ろにリキッドグラスを敷けない OS では、透けない面にする（support/ui/components/glass/glass.css）
  if (!ground.desktop()) document.documentElement.dataset.ground = "none";
  const { ClipboardWindowPage } =
    await import("./views/clipboard_window/page.tsx");
  render(
    () => (
      <ClipboardWindowPage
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
    native: tauriNative,
    termRelay: tauriTermRelay,
    tabRelay: tauriTabRelay,
    detach: tauriDetach,
    restoreDetached: tauriRestoreDetached,
    store: browserStore(),
    tabApps: tauriTabApps,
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
    ground,
  };
  // ターミナル（coneko-term）は wasm を読み終えてから作る。読み込めないと Dialog が真っ白になるので、理由を出す
  try {
    await init();
    const { MainWindowPage } = await import("./views/main_window/page.tsx");
    render(() => <MainWindowPage ports={ports} />, root);
  } catch (e) {
    console.error("failed to load coneko-term", e);
    root.textContent = T("boot.error", { error: String(e) });
  }
}
