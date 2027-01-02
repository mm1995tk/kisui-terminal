// Detached Window の画面（#606）。Main Window から移したタブを 1 つ表示する、別の Window の中身。
// 設計は docs/design/detached-window.md。Window を作る・閉じる・前に出すのは Tauri の側（detached_window.rs）。
//
// 出すのは、Main Window の画面が渡す並び（features/workspaces/detached_tab_screen.ts）のとおりの Pane。ターミナル（#609）・内蔵ブラウザの
// ページ（#608）・DB（#611）を、Main Window と同じ土台（app/desktop/src/panes/）で、Window いっぱいに並べる（種類の違う Pane を並べた Tab も。#753）。
// - ターミナルは、Main Window と同じ部品（pane-apps/terminal/ui/views/）で描く。kisui serve とのやりとりは、Main Window の画面に中継してもらう。
//   App のペインも、同じ中継で描く。ほかのターミナルでないペイン（動画・画像・PDF）の中身は、まだ無い。
// - ページそのものは、native 側がこの Window に移した子の webview で、画面（DOM）の上に重なる（pane-apps/browser/ui/views/detached/pages.ts）。URL バーなどの部品は、まだ無い。
// - DB は、Main Window の画面が持つ中身を描く（pane-apps/db-client/ui/views/detached_db_app.tsx）。
// この Window での操作（リーダー。#614）：Main Window と同じキーで入り、ワークスペースやタブの切り替え（Main Window を前に出して
// そこで行う）・タブを Main Window へ戻す・ペインの操作をする（keys.ts・detached_leader_menu.tsx）。
// ペインを分ける・閉じる・フォーカスしているペインだけを出す・リサイズモードは、Main Window と同じ Shortcut（detached_keys.ts）。
// タブを持っていない Window では、何も出さない（地の色だけ）。
//
// 中身を足すときの決まり：
// - ワークスペースとタブの状態の持ち主は Main Window の画面。この画面は状態を書かない（webview の記録＝localStorage は
//   同じ origin の画面で共有されるので、2 か所から書くと壊れる）。記録の受け口（KeyValueStore）を、この画面に渡さない。
// - `kisui serve` への接続も Main Window の画面が持つ。この画面は Main Window に中継してもらう。
// - 人に聞く Dialog や知らせ（ssh の質問・OS の通知の答え・「閉じる」の頼みなど）は、Main Window の画面だけが受けて処理する。
// - メインウィンドウ（views/main_window/）とクリップボードの履歴の Window（views/clipboard_window/）の部品を直に読まない。共に使う部品は views/modules・ui/components に置く。
import {
  createEffect,
  createMemo,
  createSignal,
  mapArray,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";

import { PaneGrid } from "../../panes/pane_grid.tsx";
import { IS_MAC, type KeyLike } from "../../features/commands/gui_keys.ts";
import {
  detachedTabKey,
  type DetachedTabOp,
} from "../../features/serve_panes/detached_keys.ts";
import { createDetachedPanes } from "../../features/serve_panes/detached_panes.ts";
import type { RelayTab } from "../../features/serve_panes/detached_relay.ts";
import type { DetachedTermOs } from "../../features/serve_panes/detached_relay-client.ts";
import { createAppTerminal } from "../../features/serve_panes/app_terminal.ts";
import { createDetachedTerminal } from "../../features/serve_panes/detached_terminal.ts";
import type { DetachedRequest } from "../../features/workspaces/detach.ts";
import {
  createDetachedTab,
  type DetachedTabOs,
} from "../../features/workspaces/detached_tab_screen.ts";
import { createAppStates } from "../../features/apps/states.ts";
import { labelOf } from "../../features/sessions/machines.ts";
import { paneKey } from "../../features/workspaces/mixed.ts";
import { refKey, termKey } from "../../features/workspaces/model.ts";
import { createTabPanes } from "../../features/workspaces/tab_panes.ts";
import { paneMapOf } from "../../features/workspaces/tab_pane-map.ts";
import type {
  SplitDir,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import { refuseClipboard } from "../../features/clipboard/app_read.ts";
import { T } from "../../i18n/index.ts";
import { startPaneFocus } from "../modules/start_pane_focus.ts";
import { othersText, servePanes } from "../modules/apps/serve_panes.tsx";
import { PanesDialog } from "../modules/panes_dialog/panes_dialog.tsx";
import type { AppOutside, AppViews } from "../modules/apps/view.ts";
import type { RunningPane } from "../../features/serve_panes/group.ts";
import type { ProgramApp } from "../modules/apps/program_view.ts";
import { CloseCard } from "../modules/closing/close_card.tsx";
import {
  createDetachedTabApps,
  type DetachedTabAppsOs,
} from "../../registry/detached.tsx";
import { DetachedAppPane } from "./detached_app_pane.tsx";
import {
  DETACHED_MENU_HEIGHT,
  DetachedLeaderMenu,
} from "./detached_leader_menu.tsx";
import { createDetachedKeys } from "./keys.ts";
import { createNote } from "./note.ts";
import { createScreenFocus, focusFirst } from "./screen_focus.ts";
import { detachedProgramOutside } from "./program_outside.ts";
import type { WindowGround as Ground } from "../modules/window_ground/ground.ts";
import { WindowGround } from "../modules/window_ground/window_ground.tsx";
import { glass } from "#support/ui/components/glass/glass.tsx";
import "./detached_window.css";

/** この画面が、外（Tauri の native 側）に頼むこと。 */
export interface DetachedWindowOs {
  /** 出している Tab の並び */
  tab: DetachedTabOs;
  /** Tab に置く App（内蔵ブラウザのページ・DB のタブ） */
  tabApps: DetachedTabAppsOs;
  /** Terminal tab の中継。ターミナルの部品を読み込めなかったときは渡さない（ターミナルは描かない） */
  term?: (tab: RelayTab) => DetachedTermOs;
  /** Main Window に頼む（リーダーの操作） */
  request: (op: DetachedRequest) => Promise<void>;
  /** この Window がキーを受けられるようになったことを、native 側に知らせる（開き直した Window は、それから前に出る） */
  ready: () => Promise<void>;
  /** Window の地（後ろのデスクトップか画像と、リキッドグラスの面） */
  ground: Ground;
}

/**
 * 中身が出たら（shown が 0 でない数になったら。数が替わるたびに 1 回）、キーを向けている Pane にキーを向ける。ターミナルは、フォントを読み終えて開くまでキーを
 * 受けないので、向けられるまで 1 フレームごとに試す（Main Window の起動のときと同じ。startPaneFocus）。利用者が先に押したら、
 * やめる。キーを打っただけではやめない：開き直した Window は、ターミナルがキーを受けるより先に前に出ることがあり、そこでやめると、
 * 続けて打った字がどこにも入らない。tryFocus は、向けてみて、向け終えたかを返す関数（screen_focus.ts の focusFirst）。
 * sent は、向け終えたら呼ぶ。
 * Solid の所有者の中で呼ぶ。
 */
function focusWhenShown(
  shown: () => number,
  tryFocus: () => boolean,
  sent: () => void,
): void {
  let stop: (() => void) | undefined;
  let last = 0;
  createEffect(() => {
    const now = shown();
    if (now === 0 || now === last) return;
    last = now;
    stop?.();
    stop = startPaneFocus({
      nextFrame: (cb) => {
        const h = requestAnimationFrame(cb);
        return () => cancelAnimationFrame(h);
      },
      onUserInput: (cb) => {
        window.addEventListener("pointerdown", cb, true);
        return () => window.removeEventListener("pointerdown", cb, true);
      },
      tryFocus: () => {
        if (!tryFocus()) return "retry";
        sent();
        return "done";
      },
    });
  });
  onCleanup(() => stop?.());
}

/** この Window に、Dialog（ペインの Dialog・閉じてよいかの確認・App の Dialog）が出ているか。 */
const modalOpen = () => document.querySelector("dialog[open]") !== null;

/** Detached Window の中身。 */
export function DetachedWindowPage(props: {
  os: DetachedWindowOs;
  /** App の名前 → 描く部品 */
  appViews: AppViews;
  /** ペインのプログラム（ターミナル） */
  program: ProgramApp;
}): JSX.Element {
  // 部品は作り直さないので、持ち物は 1 回だけ取り出す
  const { os } = props;
  let ground: HTMLDivElement | undefined;
  const tab = createDetachedTab({ os: os.tab });
  /** できなかったことの知らせ（少しの間だけ、Window の下に出す） */
  const { note, tell } = createNote();

  // ---- 中身（種類ごと）----
  const termKeys = () =>
    tab
      .refs()
      .flatMap((r) => (r.kind === "term" ? termKey(r.target, r.ws) : []));
  // 閉じてよいかを聞いている、プログラムが動いているペイン（無ければ null）
  const [closingPane, setClosingPane] = createSignal<RunningPane | null>(null);
  const answerClosePane = (yes: boolean) => {
    const p = closingPane();
    setClosingPane(null);
    if (yes) p?.close();
  };
  /** この Window にある Terminal tab（termKey は同じ間、同じもの） */
  const terminals = createMemo(
    mapArray(
      () => (os.term ? termKeys() : []),
      (key) => {
        const [, target, ws] = JSON.parse(key) as [string, string, WorkspaceId];
        const term = createDetachedTerminal({
          os: os.term!({ machine: target, workspace: ws }),
          newProgram: props.program.create,
          onKept: (why) =>
            tell(`${T("pane.kept.title")}\n${T(`pane.kept.${why}`)}`),
          onRunning: setClosingPane,
        });
        const contents = servePanes({
          program: props.program.view,
          outside: {
            ...detachedProgramOutside,
            failed: (p) => tell(`${p.title}\n${p.error}`),
          },
          keyOf: (id) => paneKey(target, ws, id),
          machine: () => tab.machineOf(target),
          titleOf: (id) => term.group()?.titles[id],
          coverOf: (id) => term.group()?.coverOf(id),
          renderExtra: ({ pane, view, onClose }) =>
            pane.kind === "app" ? (
              <DetachedAppPane
                pane={pane}
                port={term.appPort(pane.id)}
                views={props.appViews}
                view={view}
                machine={tab.machineOf(target)}
                outside={outsideOf(target, ws, pane.over ?? pane.id)}
                context={tab.context}
                onClose={onClose}
                closeRef={(close) => term.group()?.setCloser(pane.id, close)}
              />
            ) : (
              // ほかの、ターミナルでないペインの中身は、この Window ではまだ描けない
              <div
                class="pane detached-extra"
                role="status"
                hidden={view.hidden()}
                data-active={view.active() ? "" : undefined}
                style={view.place()}
                onMouseDown={view.onFocus}
              >
                {T("terminal.detachedPane")}
              </div>
            ),
          onCloseExtra: (id) => term.group()?.closeExtra(id),
          onLeaveExtra: () => focusActive(),
        });
        return {
          target,
          ws,
          group: term.group,
          panes: () =>
            contents(term.group()?.list ?? [], term.group()?.extras ?? []),
        };
      },
    ),
  );
  /**
   * マシン target のタブ ws の App のペイン pane（ターミナルの場所に出している App なら、そのターミナル）が、この画面に頼むこと
   * （URL を開くことは、DetachedAppPane が受ける）。足すターミナルに環境変数を渡すことは、native 側が通さない（detached_term.rs）ので、
   * 渡さない。境目の位置は記録しない
   */
  function outsideOf(
    target: string,
    ws: WorkspaceId,
    pane: string,
  ): Omit<AppOutside, "openUrl"> {
    const terminal = createAppTerminal({
      pane,
      group: () => groupOf(target, ws),
      zoomed: () => zoom() && canZoom(target, ws),
      zoom: () => void tabPanes.setZoom(true),
      show: (id) => {
        tabPanes.setZoom(false);
        groupOf(target, ws)?.activate(id);
        focusActive();
      },
      split: () => splitTerminal({ target, ws, pane }, "down"),
    });
    return {
      copy: (text) =>
        void detachedProgramOutside.clipboard
          .write({ kind: "text", text })
          .catch(() => {}),
      readClipboard: refuseClipboard,
      copied: () => {},
      terminal: (act, text) => terminal(act, text),
      store: undefined,
    };
  }
  const groupOf = (target: string, ws: WorkspaceId) =>
    terminals()
      .find((t) => t.target === target && t.ws === ws)
      ?.group();

  // ---- Pane の操作（Main Window と同じもの）----
  /** キーを向けている Pane に、キーを向ける関数（PaneGrid から受け取る） */
  let focusGrid: () => boolean = () => false;
  const focusActive = () => focusGrid();
  // ターミナルのタブだけのとき、キーを向けている Pane だけを出しているか（この画面だけで持つ。Main Window の同じ状態とは別）
  const [zoom, setZoom] = createSignal(false);
  const canZoom = (target: string, ws: WorkspaceId) => {
    const g = groupOf(target, ws);
    return !!g && g.list.length + g.extras.length > 1;
  };
  async function splitTerminal(
    at: { target: string; ws: WorkspaceId; pane: string },
    dir: SplitDir,
  ): Promise<string | undefined> {
    // 隠しているペインがあれば先に戻す（足したペインが見えないままになるため）
    tabPanes.setZoom(false);
    const g = groupOf(at.target, at.ws);
    if (!g || !(await g.add(dir, at.pane))) return undefined;
    focusActive();
    return g.activeId;
  }
  // この Window に出している App の知らせ（ペインの Dialog の図に、名前を出す）
  const appStates = createAppStates();
  const tabPanes = createTabPanes({
    workspaces: tab.workspaces,
    pageTabs: tab.pageTabs,
    shownPages: tab.shownPages,
    groupOf,
    termZoom: {
      zoomed: (t, ws) => zoom() && canZoom(t, ws),
      can: canZoom,
      set: (_t, _ws, on) => {
        setZoom(on);
        focusActive();
      },
    },
    splitTerminal,
    closePage: tab.closePage,
    // ここに出している Tab は、並びのとおりに出す（この Window には、浮かせる操作が無い）
    detached: () => true,
    labelOf: (target) => tab.machineOf(target)?.label ?? labelOf([], target),
    appTitleOf: appStates.titleOf,
    focusTerminal: () => queueMicrotask(focusActive),
  });
  const resize = createDetachedPanes({ panes: tabPanes, focusActive });
  const paneMap = paneMapOf(tabPanes);
  const shown = tabPanes.shown;
  /** ペインの操作（分ける・閉じる・Dialog など）ができる Tab か。ページ 1 つだけの Tab には、ペインが無い */
  const hasPanes = () => {
    const t = shown();
    return !!t && (!!t.mixed || t.refs[0].kind === "term");
  };
  // ペインの Dialog（リーダーの p）が出ているか
  const [dialog, setDialog] = createSignal(false);
  // ペインの操作ができない Tab になった（Dialog の x でターミナルを閉じて、ページ 1 つだけが残った）ら、Dialog も閉じる。
  // 開いたことにしておくと、残ったページを隠したままになる
  createEffect(() => {
    if (dialog() && !hasPanes()) closeDialog();
  });
  const closeDialog = () => {
    setDialog(false);
    // 開く前にキーがあったペインは、閉じた・隠したペインのことがある。今のペインにキーを向ける
    queueMicrotask(focusActive);
  };

  function run(op: DetachedTabOp) {
    switch (op.kind) {
      case "split":
        void tabPanes.split(op.dir);
        return;
      case "close":
        // 最後の Pane を閉じると、Main Window の画面が、この Window を閉じる
        tabPanes.close();
        return;
      case "zoom":
        if (tabPanes.canZoom()) tabPanes.setZoom();
        return;
      case "resize":
        resize.setResizeMode(!resize.resizing());
        return;
    }
  }

  // ---- キー ----
  const keys = createDetachedKeys({
    mac: IS_MAC,
    hasTab: () => shown() !== undefined,
    control: {
      modal: modalOpen,
      resizing: resize.resizing,
      resizeKey: resize.resizeKey,
      hasPanes,
      openWindow: () => setDialog(true),
      // ページの上に案内を重ねている間（macOS）は、ページを前に戻したあとで、ページの側が戻す（onBack）
      refocus: () => {
        if (!tabApps.anyPage() || !tabApps.canFloat()) focusActive();
      },
    },
    request: (op) => void os.request(op).catch(() => {}),
  });
  /**
   * リーダーを通さない Shortcut を受ける。受けたら true（ターミナルのプログラムには渡さない）。ペインの無い Tab・Dialog の間・
   * リサイズモードの間は受けない（Dialog とリーダー（keys.ts）のキーに任せる）
   */
  function shortcut(e: KeyLike): boolean {
    if (!hasPanes() || modalOpen() || resize.resizing()) return false;
    const op = detachedTabKey(e, IS_MAC);
    if (op === null) return false;
    if (op !== "none" && !e.repeat) run(op);
    return true;
  }

  /** Window の下の端の案内（リーダーかリサイズモードの）が出ているか */
  const hinting = () => keys.leader() !== null || resize.resizing();

  // ---- Tab に置く App（内蔵ブラウザのページ・DB のタブ） ----
  const pageOnly = () => {
    const t = shown();
    return !!t && !t.mixed && t.refs[0].kind === "browser";
  };
  const tabApps = createDetachedTabApps({
    os: os.tabApps,
    refs: tab.refs,
    machineOf: tab.machineOf,
    context: tab.context,
    tell: appStates.tell,
    pageOnly,
    floating: hinting,
    ground: () => ground,
    onBack: () => {
      if (!hinting() && !modalOpen()) focusActive();
    },
  });
  // ページの上に案内を重ねられない OS は、Main Window と同じく、案内の行の分だけ Pane の下の端を上げて避ける
  const reserved = () =>
    hinting() && tabApps.anyPage() && !tabApps.canFloat()
      ? DETACHED_MENU_HEIGHT
      : 0;
  const panes = createMemo(() => [
    ...terminals().flatMap((t) => t.panes()),
    ...tabApps.panes(),
  ]);

  /** Pane leaf が、内蔵ブラウザのページか */
  const isPage = (leaf: string | undefined) =>
    leaf !== undefined &&
    tab.refs().some((r) => r.kind === "browser" && refKey(r) === leaf);
  /** キーを画面に残しておく間か（リーダー・Dialog・リサイズモード） */
  const held = () => hinting() || modalOpen();
  /** キーを向けている Pane が、内蔵ブラウザのページか */
  const onPage = () => isPage(shown()?.active);
  /** 画面の中の要素（ターミナルの入力欄など）が、キーを受けているか */
  const taken = () =>
    !!document.activeElement && document.activeElement !== document.body;
  focusWhenShown(
    // Main Window で選んでいた中身が後から移ってきたら、もう一度向ける
    () => (panes().length > 0 ? 1 + tab.arrived() : 0),
    () =>
      focusFirst({
        held,
        onPage,
        taken,
        focusActive,
      }),
    () => void os.ready().catch(() => {}),
  );

  onMount(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!shortcut(e)) return;
      e.preventDefault();
      e.stopPropagation();
    };
    // Window が前に出て、画面にキーが来たら、キーを向けている Pane に向ける（リーダー・Dialog・リサイズモードの間は、画面に残す）
    const screen = createScreenFocus({
      later: (cb, ms) => {
        const h = setTimeout(cb, ms);
        return () => clearTimeout(h);
      },
      held,
      onPage,
      taken,
      focusActive,
    });
    window.addEventListener("keydown", onKey, true);
    window.addEventListener("focus", screen.came);
    window.addEventListener("blur", screen.left);
    window.addEventListener("pointerdown", screen.pressed, true);
    const offs: (() => void)[] = [];
    let disposed = false;
    onCleanup(() => {
      disposed = true;
      window.removeEventListener("keydown", onKey, true);
      window.removeEventListener("focus", screen.came);
      window.removeEventListener("blur", screen.left);
      window.removeEventListener("pointerdown", screen.pressed, true);
      screen.left();
      offs.forEach((f) => f());
    });
    void Promise.all([
      // macOS のメニューの「閉じる」（Cmd+W）。メニューが先に受けたときは、キーが画面に届かないので、native 側の知らせで受ける
      os.tab.onClosePane(() => {
        if (hasPanes() && !modalOpen()) run({ kind: "close" });
      }),
      // ページを押した。キーはもうページにある
      tabApps.onPageFocus((leaf) => {
        if (keys.leader() !== null) return false;
        tabPanes.activate(leaf);
        return true;
      }),
      // ページで、リーダーか Shortcut が押された。native 側は、キーをこの画面に移してから知らせる。リーダーに入った（入ったまま）なら、
      // 次のキーもこの画面で受けるので、キーを Pane に戻すのは出たあと
      tabApps.onPageKey((e) => {
        if (keys.handle(e)) return;
        shortcut(e);
        if (keys.leader() === null && !resize.resizing()) focusActive();
      }),
    ])
      .then((fs) => (disposed ? fs.forEach((f) => f()) : offs.push(...fs)))
      .catch((e) => console.error("detached window: cannot listen", e));
  });

  return (
    <>
      <WindowGround ground={os.ground} ref={(el) => (ground = el)} />
      <main
        class="detached-window"
        data-screen="detached-window"
        data-page-only={pageOnly() ? "" : undefined}
        style={{ bottom: `${reserved()}px` }}
        onMouseDown={(e) => {
          // すき間を押しても、キーの行き先を外さず、今のペインに向ける
          if (e.target !== e.currentTarget) return;
          e.preventDefault();
          focusActive();
        }}
      >
        <PaneGrid
          label={T("terminal.label")}
          tab={{
            panes: panes(),
            layout: shown()?.tree,
            active: shown()?.active,
            zoomed: shown()?.zoomed ?? false,
          }}
          othersText={othersText}
          litBorder={resize.litBorder()}
          onBorder={(k, r) => void tabPanes.setBorder(k, r)}
          onActivate={(id) => void tabPanes.activate(id)}
          focusRef={(f) => (focusGrid = f)}
        />
      </main>
      <Show when={resize.resizing()}>
        <p
          class="detached-resize-hint"
          {...glass("float", "small")}
          role="status"
        >
          {T("terminal.detachedResize")}
        </p>
      </Show>
      <Show when={note()}>
        <p
          class="detached-note"
          {...glass("float", "small")}
          data-overlay=""
          role="alert"
        >
          {note()}
        </p>
      </Show>
      <Show when={dialog() && hasPanes()}>
        <PanesDialog
          panes={paneMap}
          detached
          onDetach={() => void os.request("attach").catch(() => {})}
          onFocusPane={(id) => {
            // 先に Dialog を閉じる（閉じると、開く前にフォーカスがあった所へ戻る）
            closeDialog();
            tabPanes.focusPane(id);
          }}
          onResize={() => {
            closeDialog();
            resize.setResizeMode(true);
          }}
          onCancel={closeDialog}
        />
      </Show>
      <Show when={closingPane()} keyed>
        {(p) => (
          <CloseCard
            what="pane"
            name={p.title}
            losses={["running"]}
            onYes={() => answerClosePane(true)}
            onNo={() => answerClosePane(false)}
          />
        )}
      </Show>
      <DetachedLeaderMenu path={keys.leader()} tree={keys.tree()} />
    </>
  );
}
