// Detached Window に置いた Terminal tab（#609）。ターミナルのペインを、Main Window と同じ部品（ui/modules/terminal/）で、
// Window いっぱいに描く。kisui serve とのやりとりは、Main Window の画面に中継してもらう（features/terminal/detachedTerminal.ts）。
//
// この Window でできるのは、そのタブの中で完結する操作：キー入力・貼り付け・大きさの変更、ペインを分ける・閉じる・
// フォーカスしているペインだけを出す（Main Window と同じ Shortcut。features/terminal/detachedKeys.ts）、ペインを押して
// キーを向ける、Pane border をドラッグして動かす。リーダーと、ターミナルでないペイン（動画・画像・PDF）の中身は、まだ無い。
import {
  createEffect,
  createSignal,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";

import { IS_MAC } from "../../features/commands/guiKeys.ts";
import type { DetachedTermOs } from "../../features/terminal/detachedRelay.ts";
import {
  detachedTabKey,
  type DetachedTabOp,
} from "../../features/terminal/detachedKeys.ts";
import { createDetachedTerminal } from "../../features/terminal/detachedTerminal.ts";
import { T } from "../../i18n/index.ts";
import { TerminalEnvContext } from "../modules/terminal/env.ts";
import { startTerminalFocus } from "../modules/terminal/startTerminalFocus.ts";
import { TerminalGrid } from "../modules/terminal/TerminalGrid.tsx";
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
): () => void {
  const onKey = (e: KeyboardEvent) => {
    if (!hasTab()) return;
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
export function TerminalTab(props: { os: DetachedTermOs }): JSX.Element {
  const term = createDetachedTerminal({ os: props.os });
  // TermGroup は signal ではないので、中身を読むたびに group() を呼ぶ（並びが変わると、読み直される）
  const group = term.group;
  // フォーカスしているペインだけを出しているか（この画面だけで持つ。Main Window の同じ状態とは別）
  const [zoomOn, setZoomOn] = createSignal(false);
  const count = () => {
    const g = group();
    return g ? g.list.length + g.extras.length : 0;
  };
  const zoomed = () => zoomOn() && count() > 1;
  /** キーを向けているペインにキーを向ける関数（TerminalGrid から受け取る） */
  let focusActive: () => void = () => {};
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
        // 隠しているペインがあれば先に戻す（足したペインが見えないままになるため）
        setZoomOn(false);
        void g.add(op.dir).then((ok) => {
          if (ok) focusActive();
        });
        return;
      case "close":
        // 最後のターミナルを閉じると、kisui serve がタブごと閉じ、Main Window の画面がこの Window を閉じる
        g.closeActive();
        return;
      case "zoom":
        if (count() > 1) setZoomOn((v) => !v);
        focusActive();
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
      ),
    );
  });

  return (
    <Show when={group() !== undefined}>
      <div
        class="detached-terminal"
        ref={root}
        data-disconnected={term.connected() ? undefined : ""}
      >
        <TerminalEnvContext.Provider value={detachedTerminalEnv}>
          <TerminalGrid
            links={group()?.list ?? []}
            layout={group()?.layout}
            titles={group()?.titles}
            active={group()?.active}
            extras={group()?.extras}
            activeExtra={group()?.activeExtra}
            renderExtra={(v) => (
              <div
                class="detached-extra"
                role="status"
                hidden={v.hidden()}
                data-active={v.active() ? "" : undefined}
                style={v.place()}
                onMouseDown={v.onFocus}
              >
                {T("terminal.detachedPane")}
              </div>
            )}
            onActivateExtra={(x) => group()?.activateExtra(x)}
            onCloseExtra={(x) => group()?.closeExtra(x)}
            onLeaveExtra={() => focusActive()}
            zoomed={zoomed()}
            onBorder={(k, r) => group()?.setBorder(k, r)}
            onActivate={(i) => group()?.setActive(i)}
            focusRef={(f) => (focusActive = f)}
          />
        </TerminalEnvContext.Provider>
      </div>
    </Show>
  );
}
