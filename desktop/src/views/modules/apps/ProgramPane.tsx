import { createSignal, Show, type Component, type JSX } from "solid-js";
import { Dynamic } from "solid-js/web";

import type { PaneView } from "../../../panes/app.ts";
import type { PaneMachine } from "../../../features/sessions/paneMachine.ts";
import type { PaneProgram } from "../../../features/serve-panes/program.ts";
import type { UrlClick } from "../../../features/urlOpen.ts";
import { PaneHead } from "../pane-head/PaneHead.tsx";
import type { ProgramOutside, ProgramViewProps } from "./programView.ts";
import "../../../panes/pane.css";
import styles from "./ProgramPane.module.css";

/**
 * kisui serve が動かすプログラムのペインの枠。kisui が描くのは、枠と地と上の端の帯で、帯の下は App の部品が描く。
 * 帯は、出すもの（マシン・名前・記録の印）があるときと、浮かせている間だけ出す。最初の画面を描けるまで、帯の下は見せない。
 */
export function ProgramPane(props: {
  /** 描く部品 */
  app: Component<ProgramViewProps>;
  program: PaneProgram;
  view: PaneView;
  /** 帯に出すマシン。見分ける相手がいなければ undefined */
  machine: PaneMachine | undefined;
  /** 帯に出す、ペインの名前（kisui pane title） */
  name: string | undefined;
  /** 通信を記録しているか（帯に印を出す） */
  proxied: boolean | undefined;
  outside: ProgramOutside;
  onUrl: ((click: UrlClick) => void) | undefined;
  /** このペインを、別の Tab を出していても前に出し、キーを向ける */
  onFront: () => void;
}): JSX.Element {
  // ペインが出ている間、口は同じ
  const { view } = props;
  let body!: HTMLDivElement;
  let focus: (() => void) | undefined;
  const [drawn, setDrawn] = createSignal(false);
  return (
    <div
      class={`pane ${styles.pane}`}
      style={view.place()}
      hidden={view.hidden()}
      data-program=""
      data-active={view.active() ? "" : undefined}
      data-later=""
      data-loading={drawn() ? undefined : ""}
      data-leaving={view.leaving() ? "" : undefined}
      data-float={view.float?.() ? "" : undefined}
      onFocusIn={() => view.onFocus()}
      onMouseDown={(e) => {
        // 帯のどこを押しても、このペインにキーを向ける（帯の下は、App が受ける）
        if (body.contains(e.target as Node)) return;
        e.preventDefault();
        focus?.();
      }}
    >
      <Show
        when={props.machine || props.name || props.proxied || !!view.float?.()}
      >
        <PaneHead
          machine={props.machine}
          name={props.name}
          proxied={props.proxied}
          float={view.float?.()}
        />
      </Show>
      <div class={styles.body} ref={body}>
        <Dynamic
          component={props.app}
          program={props.program}
          // place は、別の Tab を出している間と、App の後ろに隠れている間、visibility: hidden になる
          shown={!view.hidden() && view.place().visibility !== "hidden"}
          behind={view.behind()}
          outside={props.outside}
          onFocus={() => view.onFocus()}
          onFront={() => props.onFront()}
          onUrl={props.onUrl}
          focusRef={(f) => {
            focus = f;
            view.focusRef(f);
          }}
          onDrawn={() => {
            setDrawn(true);
            view.onDrawn();
          }}
        />
      </div>
    </div>
  );
}
