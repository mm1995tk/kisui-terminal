// Detached Window に置いた Terminal tab（#609）。ターミナルのペインを、Main Window と同じ部品（ui/modules/terminal/）で、
// Window いっぱいに描く。kisui serve とのやりとりは、Main Window の画面に中継してもらう（features/terminal/detachedTerminal.ts）。
//
// この Window でできるのは、そのタブの中で完結する操作：キー入力・貼り付け・大きさの変更、ペインを分ける・閉じる・
// フォーカスしているペインだけを出す・リサイズモード（Main Window と同じ Shortcut。features/terminal/detachedKeys.ts）、ペインを押して
// キーを向ける、Pane border をドラッグして動かす。リーダーの `a`（Actions for this tab）で、ペインを移す・入れ替える・
// リサイズモードに入る（#614）。ターミナルでないペイン（動画・画像・PDF）の中身は、まだ無い。
import {
  createEffect,
  createSignal,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";

import { PaneGrid } from "#base/panes/PaneGrid.tsx";
import { IS_MAC } from "../../features/commands/guiKeys.ts";
import type { DetachedTermOs } from "../../features/terminal/detachedRelay.ts";
import {
  detachedTabKey,
  type DetachedTabOp,
} from "../../features/terminal/detachedKeys.ts";
import { createDetachedPanes } from "../../features/terminal/detachedPanes.ts";
import { createDetachedTerminal } from "../../features/terminal/detachedTerminal.ts";
import { T } from "../../i18n/index.ts";
import { TerminalEnvContext } from "../modules/terminal/env.ts";
import { startTerminalFocus } from "../modules/terminal/startTerminalFocus.ts";
import {
  othersText,
  terminalPanes,
} from "../modules/terminal/terminalPanes.tsx";
import { TerminalWindow } from "../modules/terminal/TerminalWindow.tsx";
import type { TabControl } from "./tabControl.ts";
import { detachedTerminalEnv } from "./terminalEnv.ts";
import "./terminal-tab.css";

/**
 * タブが出たら（shown が真になったら）、1 回だけ、ターミナルにキーを向ける。ターミナルは、フォントを読み終えて開くまでキーを
 * 受けないので、向けられるまで 1 フレームごとに試す。利用者が先に押した・打ったら、あとから横取りしない（Main Window の
 * 起動のときと同じ。startTerminalFocus）。focusActive は、キーを向けているペインにキーを向ける関数。root は、ペインを
 * 置いている要素（キーがこの中に入ったら、向け終えた）。Solid の所有者の中で呼ぶ。
 */
function focusWhenShown(
  shown: () => boolean,
  focusActive: () => void,
  root: () => HTMLElement | undefined,
): void {
  let started = false;
  let stop: (() => void) | undefined;
  createEffect(() => {
    if (!shown() || started) return;
    started = true;
    stop = startTerminalFocus({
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
      tryFocus: () => {
        const a = document.activeElement;
        if (a && a !== document.body) return "done";
        focusActive();
        return root()?.contains(document.activeElement) ? "done" : "retry";
      },
    });
  });
  onCleanup(() => stop?.());
}

/**
 * この Window のタブに効くキー（detachedKeys.ts）と、macOS のメニューの「閉じる」（殻の知らせ）を聞き、操作を run に渡す。
 * Window が前に出たら、focusActive でキーをペインに向ける。hasTab が偽の間（タブを持っていない）は、キーに触らない。
 * 返す関数で、聞くのをやめる。
 */
function listenTabKeys(
  os: DetachedTermOs,
  hasTab: () => boolean,
  run: (op: DetachedTabOp) => void,
  focusActive: () => void,
  blocked: () => boolean,
): () => void {
  const onKey = (e: KeyboardEvent) => {
    // Dialog・リサイズモードの間は、Dialog とリーダー（keys.ts）のキーに任せる
    if (!hasTab() || blocked()) return;
    const op = detachedTabKey(e, IS_MAC);
    if (op === null) return;
    // kisui-terminal のキーは、ターミナルのプログラムに渡さない
    e.preventDefault();
    e.stopPropagation();
    if (op !== "none" && !e.repeat) run(op);
  };
  // Window が前に出たら、キーをペインに向ける
  const onFocus = () => focusActive();
  window.addEventListener("keydown", onKey, true);
  window.addEventListener("focus", onFocus);
  let stopped = false;
  let offClose: (() => void) | undefined;
  // macOS のメニューの「閉じる」（Cmd+W）。メニューが先に受けたときは、キーが画面に届かないので、殻の知らせで受ける
  void os
    .onClosePane?.(() => run({ kind: "close" }))
    .then((off) => {
      if (stopped) off();
      else offClose = off;
    })
    .catch((e) => console.error("detached terminal: cannot listen", e));
  return () => {
    stopped = true;
    offClose?.();
    window.removeEventListener("keydown", onKey, true);
    window.removeEventListener("focus", onFocus);
  };
}

/** この Window にある Terminal tab。タブを持っていない Window では、何も出さない。 */
export function TerminalTab(props: {
  os: DetachedTermOs;
  /** Main Window に、このタブを戻してもらう（Dialog の d） */
  onAttach: () => void;
  /** キーの処理（keys.ts）に、この中身の状態を渡す */
  bind: (c: TabControl | undefined) => void;
}): JSX.Element {
  const term = createDetachedTerminal({ os: props.os });
  // TermGroup は signal ではないので、中身を読むたびに group() を呼ぶ（並びが変わると、読み直される）
  const group = term.group;
  // フォーカスしているペインだけを出しているか（この画面だけで持つ。Main Window の同じ状態とは別）
  /** キーを向けているペインにキーを向ける関数（PaneGrid から受け取る） */
  let focusActive: () => void = () => {};
  const panes = createDetachedPanes({
    group,
    focusActive: () => focusActive(),
  });
  const contents = terminalPanes({
    titleOf: (id) => group()?.titles[id],
    // ターミナルでないペインの中身は、この Window ではまだ描けない
    renderExtra: ({ view }) => (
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
    onCloseExtra: (id) => group()?.closeExtra(id),
    onLeaveExtra: () => focusActive(),
  });
  // ペインの Dialog（リーダーの a）が出ているか
  const [dialog, setDialog] = createSignal(false);
  const closeDialog = () => {
    setDialog(false);
    // 開く前にキーがあったペインは、閉じた・隠したペインのことがある。今のペインにキーを向ける
    queueMicrotask(() => focusActive());
  };
  let root: HTMLDivElement | undefined;

  focusWhenShown(
    () => group() !== undefined,
    () => focusActive(),
    () => root,
  );

  function run(op: DetachedTabOp) {
    const g = group();
    if (!g) return;
    switch (op.kind) {
      case "split":
        void panes.splitPane(op.dir);
        return;
      case "close":
        // 最後のターミナルを閉じると、kisui serve がタブごと閉じ、Main Window の画面がこの Window を閉じる
        g.closeActive();
        return;
      case "zoom":
        if (!panes.setZoom()) focusActive();
        return;
      case "resize":
        panes.setResizeMode(!panes.resizing());
        return;
    }
  }

  onMount(() => {
    onCleanup(
      listenTabKeys(
        props.os,
        () => group() !== undefined,
        run,
        () => focusActive(),
        () => dialog() || panes.resizing(),
      ),
    );
  });
  // この Window が Terminal tab を持っている間だけ、キーの処理に渡す（持っていなければ、ほかの種類のタブの登録を上書きしない）
  createEffect(() => {
    if (group() === undefined) {
      props.bind(undefined);
      return;
    }
    props.bind({
      modal: dialog,
      resizing: panes.resizing,
      resizeKey: panes.resizeKey,
      openWindow: () => setDialog(true),
      refocus: () => focusActive(),
    });
  });
  onCleanup(() => props.bind(undefined));

  return (
    <Show when={group() !== undefined}>
      <div
        class="detached-terminal"
        ref={root}
        data-disconnected={term.connected() ? undefined : ""}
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
              panes: contents(group()?.list ?? [], group()?.extras ?? []),
              layout: group()?.layout,
              active: group()?.activeId,
              zoomed: panes.zoomed(),
            }}
            othersText={othersText}
            litBorder={panes.litBorder()}
            onBorder={(k, r) => group()?.setBorder(k, r)}
            onActivate={(id) => group()?.activatePane(id)}
            focusRef={(f) => (focusActive = f)}
          />
        </TerminalEnvContext.Provider>
        <Show when={panes.resizing()}>
          <p class="detached-resize-hint" role="status">
            {T("terminal.detachedResize")}
          </p>
        </Show>
        <Show when={dialog()}>
          <TerminalWindow
            terminals={panes}
            detached
            onDetach={props.onAttach}
            onFocusPane={(id) => {
              panes.focusPane(id);
              closeDialog();
            }}
            onResize={() => {
              closeDialog();
              panes.setResizeMode(true);
            }}
            onCancel={() => closeDialog()}
          />
        </Show>
      </div>
    </Show>
  );
}
