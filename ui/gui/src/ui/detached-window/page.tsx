// Detached Window の画面（#606）。Main Window から移したタブを 1 つ表示する、別の Window の中身。
// 設計は docs/design/detached-window.md。Window を作る・閉じる・前に出すのは Tauri の側（detached_window.rs）。
//
// 出すのは、Main Window の画面が渡す並び（features/workspaces/detachedTabScreen.ts）のとおりの Pane。ターミナル（#609）・内蔵ブラウザの
// ページ（#608）・DB（#611）を、Main Window と同じ土台（ui/gui/src/panes/）で、Window いっぱいに並べる（種類の違う Pane を並べた Tab も。#753）。
// - ターミナルは、Main Window と同じ部品（apps/terminal/ui/）で描く。kisui serve とのやりとりは、Main Window の画面に中継してもらう。
//   App のペインも、同じ中継で描く。ほかのターミナルでないペイン（動画・画像・PDF）の中身は、まだ無い。
// - ページそのものは、殻がこの Window に移した子の webview で、画面（DOM）の上に重なる（pages.ts）。URL バーなどの部品は、まだ無い。
// - DB は、Main Window の画面が持つ中身を描く（apps/db/ui/DetachedDbApp.tsx）。
// この Window での操作（リーダー。#614）：Main Window と同じキーで入り、ワークスペースやタブの切り替え（Main Window を前に出して
// そこで行う）・タブを Main Window へ戻す・ペインの操作をする（keys.ts・DetachedLeaderMenu.tsx）。
// ペインを分ける・閉じる・フォーカスしているペインだけを出す・リサイズモードは、Main Window と同じ Shortcut（detachedKeys.ts）。
// タブを持っていない Window では、何も出さない（地の色だけ）。
//
// 中身を足すときの決まり：
// - ワークスペースとタブの状態の持ち主は Main Window の画面。この画面は状態を書かない（webview の記録＝localStorage は
//   同じ origin の画面で共有されるので、2 か所から書くと壊れる）。記録の受け口（KeyValueStore）を、この画面に渡さない。
// - `kisui serve` への接続も Main Window の画面が持つ。この画面は Main Window に中継してもらう。
// - 人に聞く Dialog や知らせ（ssh の質問・OS の通知の答え・「閉じる」の頼みなど）は、Main Window の画面だけが受けて処理する。
// - メインウィンドウ（ui/main-window/）と常駐ツール（ui/utilities/）の部品を直に読まない。共に使う部品は ui/modules・ui/components に置く。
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

import type { PaneContent } from "../../panes/app.ts";
import { PaneGrid } from "../../panes/PaneGrid.tsx";
import type { DetachedPageOs } from "#apps/browser/features/detachedPage.ts";
import { pageTookKeys } from "#apps/browser/ui/pageKeys.ts";
import { IS_MAC, type KeyLike } from "../../features/commands/guiKeys.ts";
import type { DetachedDbOs } from "#apps/db/features/detachedRelay.ts";
import {
  detachedTabKey,
  type DetachedTabOp,
} from "../../features/serve-panes/detachedKeys.ts";
import { createDetachedPanes } from "../../features/serve-panes/detachedPanes.ts";
import type {
  DetachedTermOs,
  RelayTab,
} from "../../features/serve-panes/detachedRelay.ts";
import { createAppTerminal } from "../../features/serve-panes/appTerminal.ts";
import { createDetachedTerminal } from "../../features/serve-panes/detachedTerminal.ts";
import type { DetachedRequest } from "../../features/workspaces/detach.ts";
import {
  createDetachedTab,
  type DetachedTabOs,
} from "../../features/workspaces/detachedTabScreen.ts";
import { createAppStates } from "../../features/apps/states.ts";
import { labelOf } from "../../features/sessions/machines.ts";
import { paneKey } from "../../features/workspaces/mixed.ts";
import { browserKey, dbKey, termKey } from "../../features/workspaces/model.ts";
import {
  createTabPanes,
  paneMapOf,
} from "../../features/workspaces/tabPanes.ts";
import type {
  SplitDir,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import { T } from "../../i18n/index.ts";
import { TerminalEnvContext } from "#apps/terminal/ui/env.ts";
import { startPaneFocus } from "../modules/startPaneFocus.ts";
import { othersText, terminalPanes } from "#apps/terminal/ui/terminalPanes.tsx";
import { PanesDialog } from "../modules/panes-dialog/PanesDialog.tsx";
import type { AppOutside, AppViews } from "../modules/apps/view.ts";
import type { RunningPane } from "../../features/serve-panes/group.ts";
import type { NewProgram } from "../../features/serve-panes/program.ts";
import { CloseCard } from "../modules/closing/CloseCard.tsx";
import { DetachedDbApp } from "#apps/db/ui/DetachedDbApp.tsx";
import { TabAppPane } from "../modules/apps/TabAppPane.tsx";
import { DetachedAppPane } from "./DetachedAppPane.tsx";
import {
  DETACHED_MENU_HEIGHT,
  DetachedLeaderMenu,
} from "./DetachedLeaderMenu.tsx";
import { createDetachedKeys } from "./keys.ts";
import { createNote } from "./note.ts";
import { PagePane } from "./PagePane.tsx";
import { createDetachedPages } from "./pages.ts";
import { createScreenFocus } from "./screenFocus.ts";
import { detachedTerminalEnv } from "./terminalEnv.ts";
import type { WindowGround as Ground } from "../modules/window-ground/ground.ts";
import { WindowGround } from "../modules/window-ground/WindowGround.tsx";
import { glass } from "#ui-kit/components/Glass.tsx";
import "./detached-window.css";

/** この画面が、外（Tauri の殻）に頼むこと。 */
export interface DetachedWindowOs {
  /** 出している Tab の並び */
  tab: DetachedTabOs;
  /** 内蔵ブラウザのページ */
  page: DetachedPageOs;
  /** Terminal tab の中継。ターミナルの部品を読み込めなかったときは渡さない（ターミナルは描かない） */
  term?: (tab: RelayTab) => DetachedTermOs;
  /** Database tab の中継 */
  db: (tab: string) => DetachedDbOs;
  /** Main Window に頼む（リーダーの操作） */
  request: (op: DetachedRequest) => Promise<void>;
  /** Window の地（後ろのデスクトップか画像と、リキッドグラスの面） */
  ground: Ground;
}

/**
 * 中身が出たら（shown が 0 でない数になったら。数が替わるたびに 1 回）、キーを向けている Pane にキーを向ける。ターミナルは、フォントを読み終えて開くまでキーを
 * 受けないので、向けられるまで 1 フレームごとに試す。利用者が先に押した・打ったら、あとから横取りしない（Main Window の
 * 起動のときと同じ。startPaneFocus）。tryFocus は、向けてみて、向け終えたかを返す関数。Solid の所有者の中で呼ぶ。
 */
function focusWhenShown(shown: () => number, tryFocus: () => boolean): void {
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
        window.addEventListener("keydown", cb, true);
        window.addEventListener("pointerdown", cb, true);
        return () => {
          window.removeEventListener("keydown", cb, true);
          window.removeEventListener("pointerdown", cb, true);
        };
      },
      tryFocus: () => (tryFocus() ? "done" : "retry"),
    });
  });
  onCleanup(() => stop?.());
}

/** Detached Window の中身。 */
export function DetachedWindowPage(props: {
  os: DetachedWindowOs;
  /** App の名前 → 描く部品 */
  appViews: AppViews;
  /** ペインのプログラムを受け持つものの作り方 */
  newProgram: NewProgram;
}): JSX.Element {
  // 部品は作り直さないので、持ち物は 1 回だけ取り出す
  const { os } = props;
  let root!: HTMLElement;
  let ground: HTMLDivElement | undefined;
  const tab = createDetachedTab({ os: os.tab });
  /** できなかったことの知らせ（少しの間だけ、Window の下に出す） */
  const { note, tell } = createNote();

  // ---- 中身（種類ごと）----
  const keysOf = (kind: "term" | "db" | "browser") => () =>
    tab
      .refs()
      .flatMap((r) =>
        r.kind !== kind
          ? []
          : r.kind === "term"
            ? termKey(r.target, r.ws)
            : r.id,
      );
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
      () => (os.term ? keysOf("term")() : []),
      (key) => {
        const [, target, ws] = JSON.parse(key) as [string, string, WorkspaceId];
        const term = createDetachedTerminal({
          os: os.term!({ machine: target, workspace: ws }),
          newProgram: props.newProgram,
          onKept: (why) =>
            tell(`${T("pane.kept.title")}\n${T(`pane.kept.${why}`)}`),
          onRunning: setClosingPane,
        });
        const contents = terminalPanes({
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
   * （URL を開くことは、DetachedAppPane が受ける）。足すターミナルに環境変数を渡すことは、殻が通さない（detached_term.rs）ので、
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
        void detachedTerminalEnv.clipboard
          .write({ kind: "text", text })
          .catch(() => {}),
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
    browserTabs: tab.browserTabs,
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
      modal: dialog,
      resizing: resize.resizing,
      resizeKey: resize.resizeKey,
      hasPanes,
      openWindow: () => setDialog(true),
      // ページの上に案内を重ねている間（macOS）は、ページを前に戻したあとで、pages.ts が戻す
      refocus: () => {
        if (!pages.any() || !pages.canFloat()) focusActive();
      },
    },
    request: (op) => void os.request(op).catch(() => {}),
  });
  /**
   * リーダーを通さない Shortcut を受ける。受けたら true（ターミナルのプログラムには渡さない）。ペインの無い Tab・Dialog の間・
   * リサイズモードの間は受けない（Dialog とリーダー（keys.ts）のキーに任せる）
   */
  function shortcut(e: KeyLike): boolean {
    if (!hasPanes() || dialog() || resize.resizing()) return false;
    const op = detachedTabKey(e, IS_MAC);
    if (op === null) return false;
    if (op !== "none" && !e.repeat) run(op);
    return true;
  }

  /** Window の下の端の案内（リーダーかリサイズモードの）が出ているか */
  const hinting = () => keys.leader() !== null || resize.resizing();

  // ---- 内蔵ブラウザのページ ----
  const pages = createDetachedPages({
    os: os.page,
    floating: hinting,
    ground: () => ground,
    onBack: () => {
      if (!hinting() && !dialog()) focusActive();
    },
  });
  const pageOnly = () => {
    const t = shown();
    return !!t && !t.mixed && t.refs[0].kind === "browser";
  };
  // ページの上に案内を重ねられない OS は、Main Window と同じく、案内の行の分だけ Pane の下の端を上げて避ける
  const reserved = () =>
    hinting() && pages.any() && !pages.canFloat() ? DETACHED_MENU_HEIGHT : 0;

  const pagePanes = createMemo(
    mapArray(keysOf("browser"), (id): PaneContent => ({
      id: browserKey(id),
      render: (view) => (
        <PagePane
          id={id}
          view={view}
          pages={pages}
          alone={pageOnly}
          covered={dialog}
        />
      ),
    })),
  );
  /** DB のタブ id の接続のマシン */
  const dbMachine = (id: string) =>
    tab
      .refs()
      .flatMap((r) =>
        r.kind === "db" && r.id === id ? (tab.machineOf(r.target) ?? []) : [],
      )[0];
  const dbPanes = createMemo(
    mapArray(keysOf("db"), (id): PaneContent => ({
      id: dbKey(id),
      render: (view) => (
        <TabAppPane
          app={(p) => (
            <DetachedDbApp
              {...p}
              os={os.db(id)}
              tell={(m) => appStates.tell(dbKey(id), m)}
            />
          )}
          kind="db"
          id={id}
          view={view}
          context={tab.context}
          machine={dbMachine(id)}
        />
      ),
    })),
  );
  const panes = createMemo(() => [
    ...terminals().flatMap((t) => t.panes()),
    ...pagePanes(),
    ...dbPanes(),
  ]);

  /** Pane leaf が、内蔵ブラウザのページか */
  const isPage = (leaf: string | undefined) =>
    leaf !== undefined && pagePanes().some((p) => p.id === leaf);
  focusWhenShown(
    // Main Window で選んでいた中身が後から移ってきたら、もう一度向ける
    () => (panes().length > 0 ? 1 + tab.arrived() : 0),
    () => {
      const a = document.activeElement;
      if (a && a !== document.body) return true;
      // 並びが届いた直後は、Pane をまだ描いていないので、向ける先が無い。ページは、向けても document.activeElement に出ないので、
      // 向けられたかで決める
      const sent = focusActive();
      return (
        (sent && isPage(shown()?.active)) ||
        root.contains(document.activeElement)
      );
    },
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
      held: () => hinting() || dialog(),
      onPage: () => isPage(shown()?.active),
      taken: () =>
        !!document.activeElement && document.activeElement !== document.body,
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
      // macOS のメニューの「閉じる」（Cmd+W）。メニューが先に受けたときは、キーが画面に届かないので、殻の知らせで受ける
      os.tab.onClosePane(() => {
        if (hasPanes() && !dialog()) run({ kind: "close" });
      }),
      // ページを押した。キーはもうページにある
      os.page.onPageFocus((id) => {
        if (keys.leader() !== null || !pageTookKeys()) return;
        tabPanes.activate(browserKey(id));
        // 問いの答えを待っているページは動かないので、キーは問いに向ける
        if (pages.ask(id)) pages.focus(id);
      }),
      // ページで、リーダーか Shortcut が押された。殻は、キーをこの画面に移してから知らせる。リーダーに入った（入ったまま）なら、
      // 次のキーもこの画面で受けるので、キーを Pane に戻すのは出たあと
      os.page.onPageKey((e) => {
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
        ref={root}
        style={{ bottom: `${reserved()}px` }}
        onMouseDown={(e) => {
          // すき間を押しても、キーの行き先を外さず、今のペインに向ける
          if (e.target !== e.currentTarget) return;
          e.preventDefault();
          focusActive();
        }}
      >
        <TerminalEnvContext.Provider value={detachedTerminalEnv}>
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
        </TerminalEnvContext.Provider>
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
        <p class="detached-note" {...glass("float", "small")} role="alert">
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
            loss="running"
            onYes={() => answerClosePane(true)}
            onNo={() => answerClosePane(false)}
          />
        )}
      </Show>
      <DetachedLeaderMenu path={keys.leader()} tree={keys.tree()} />
    </>
  );
}
