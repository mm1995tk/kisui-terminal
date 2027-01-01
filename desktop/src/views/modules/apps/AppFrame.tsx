import { createSignal, onCleanup, Show, type JSX } from "solid-js";

import type { PaneView } from "../../../panes/app.ts";
import type { PaneMachine } from "../../../features/sessions/paneMachine.ts";
import { PaneHead } from "../pane-head/PaneHead.tsx";
import { pressedBar } from "./barPress.ts";
import styles from "./AppFrame.module.css";

/** 枠の中の App に渡す口。 */
export interface FrameApp {
  /** 帯の、App の部分の要素 */
  bar: HTMLElement;
  /** 帯を出すかを替える（はじめは出している） */
  useBar: (on: boolean) => void;
  /** この Pane にキーを向ける関数を渡す（部品が無くなるとき undefined を渡す） */
  focusRef: (focus: (() => void) | undefined) => void;
}

/**
 * App の Pane の枠。kisui が描くのは、枠と、上の端の帯のうち自分の部分だけ。帯の残りと、帯の下は App に渡し、何が描かれているかは
 * 知らない。帯のどこを押しても、この Pane にキーが向く（ボタンや欄は、自分でキーを受ける）。
 */
export function AppFrame(props: {
  /** App の種類。キーの一覧（`?`）が、どこで押したかを見分けるのに使う */
  kind: string;
  view: PaneView;
  /** 帯に出すマシン。見分ける相手がいなければ undefined */
  machine: PaneMachine | undefined;
  /** 通信を記録しているか（帯に印を出す） */
  proxied?: boolean;
  /** 帯の下に描く App。帯ができてから、1 回だけ呼ぶ */
  children: (app: FrameApp) => JSX.Element;
}): JSX.Element {
  // Pane が出ている間、口は同じ
  const { view } = props;
  let frame!: HTMLDivElement;
  let focus: (() => void) | undefined;
  const [bar, setBar] = createSignal<HTMLElement>();
  const [barUsed, setBarUsed] = createSignal(true);
  // App の iframe（PDF）の中を押すと、フォーカスは中の文書に移り、focusin も mousedown も来ない。window の blur で、iframe が新しい
  // フォーカスの持ち主なら、この Pane を今の Pane にする（Cmd+W が、違う Pane を閉じないように。#111）
  const onWindowBlur = () => {
    const el = document.activeElement;
    if (el?.tagName === "IFRAME" && frame.contains(el)) view.onFocus();
  };
  window.addEventListener("blur", onWindowBlur);
  onCleanup(() => window.removeEventListener("blur", onWindowBlur));
  return (
    <div
      class={`pane ${styles.pane}`}
      style={view.place()}
      hidden={view.hidden()}
      data-active={view.active() ? "" : undefined}
      data-float={view.float?.() ? "" : undefined}
      data-place={props.kind}
      ref={frame}
      onFocusIn={() => view.onFocus()}
      // mousedown では遅い。画像を引く操作（imageZoom.ts）は pointerdown を止めるので、mousedown も focusin も来ない
      onPointerDown={() => view.onFocus()}
      onMouseDown={(e) => {
        if (pressedBar(e, bar())) focus?.();
      }}
    >
      <PaneHead
        machine={props.machine}
        proxied={props.proxied}
        hidden={!barUsed()}
        appRef={setBar}
        float={view.float?.()}
      />
      <div class={styles.body}>
        <Show when={bar()} keyed>
          {(el) =>
            props.children({
              bar: el,
              useBar: setBarUsed,
              focusRef: (f) => {
                focus = f;
                view.focusRef(f);
              },
            })
          }
        </Show>
      </div>
    </div>
  );
}
