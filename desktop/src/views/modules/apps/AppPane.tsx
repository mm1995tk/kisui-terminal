import {
  createEffect,
  createMemo,
  createSignal,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";
import { Dynamic } from "solid-js/web";

import { DRAWN_TIMEOUT_MS, type PaneView } from "../../../panes/app.ts";
import type {
  AppEnd,
  AppPort,
  CloseAnswer,
} from "../../../features/apps/port.ts";
import type { PaneMachine } from "../../../features/sessions/paneMachine.ts";
import { T } from "../../../i18n/index.ts";
import type { ExtraPane } from "../../../infrastructure/rpc/protocol.ts";
import { Button } from "#ui-kit/components/button/Button.tsx";
import type { AppOutside, AppViewProps, AppViews } from "./view.ts";
import { PaneHead } from "../pane-head/PaneHead.tsx";
import { pressedBar } from "./barPress.ts";
import styles from "./AppPane.module.css";

/** 描く部品の無い App の代わり。App につなぐだけで、何も描かない（App は始まり、落ちればその理由が枠に出る）。 */
function NoView(props: AppViewProps): JSX.Element {
  onCleanup(
    props.port.start({ onUp() {}, onMessages() {}, onDown() {}, onExit() {} }),
  );
  onMount(() => props.onDrawn());
  return null;
}

/**
 * App のペインの枠（kisui serve が別のプロセスで動かす App。docs/design/panes.md の「App を別のプロセスで動かす」）。
 * 中身は、App の名前で views から選んだ部品が描く。App が落ちたら、部品の代わりに、理由と始め直すボタンを出す。
 */
export function AppPane(props: {
  pane: ExtraPane;
  port: AppPort;
  views: AppViews;
  view: PaneView;
  /** 帯に出すマシン。見分ける相手がいなければ undefined */
  machine: PaneMachine | undefined;
  outside: AppOutside;
  /** AppViewProps の context と同じ */
  context: AppViewProps["context"];
  /** AppViewProps の discardAsked と同じ */
  discardAsked?: boolean;
  /** ペインを閉じる（App が落ちたあとの「閉じる」） */
  onClose: () => void;
  /** AppViewProps の closeRef と同じ */
  closeRef?: (close: (() => CloseAnswer) | undefined) => void;
}): JSX.Element {
  let cell!: HTMLDivElement;
  let focusView: (() => void) | undefined;
  const [failed, setFailed] = createSignal<AppEnd>();
  const [bar, setBar] = createSignal<HTMLElement>();
  /** App が、帯の自分の部分を使っているか */
  const [barUsed, setBarUsed] = createSignal(false);
  // 口とペインは、このペインが無くなるまで替わらない
  const { pane, port, view } = props;
  /** 上の端に帯を出すか。出すものが無ければ、帯ごと出さない。浮かせている間は、つかむ所が要るので、いつも出す */
  const headed = createMemo(
    () =>
      view.float?.() !== undefined ||
      (!failed() && (props.machine !== undefined || barUsed())),
  );
  createEffect(() => {
    if (!headed()) setBar(undefined);
  });
  const [title, setTitle] = createSignal("");
  const watched: AppPort = {
    start: (h) =>
      port.start({
        ...h,
        onExit(end) {
          h.onExit(end);
          if (end.code === 0) return;
          const had = cell.contains(document.activeElement);
          setFailed(end);
          view.onDrawn();
          // 打っていた所が消えるので、キーをペインに残す
          if (had) cell.focus();
        },
      }),
    send: (messages) => port.send(messages),
  };
  const late = setTimeout(() => view.onDrawn(), DRAWN_TIMEOUT_MS);
  onCleanup(() => clearTimeout(late));
  const focus = () => (focusView ?? (() => cell.focus()))();
  view.focusRef(focus);
  onCleanup(() => view.focusRef(undefined));
  return (
    <div
      class={`pane ${styles.app}`}
      style={view.place()}
      hidden={view.hidden()}
      data-active={view.active() ? "" : undefined}
      data-later=""
      data-leaving={view.leaving() ? "" : undefined}
      data-float={view.float?.() ? "" : undefined}
      role="group"
      aria-label={title() || (pane.app ?? "")}
      tabindex="-1"
      ref={cell}
      onFocusIn={() => view.onFocus()}
      onPointerDown={() => view.onFocus()}
      onMouseDown={(e) => {
        if (pressedBar(e, bar())) focus();
      }}
    >
      <Show when={headed()}>
        <PaneHead
          machine={props.machine}
          appRef={setBar}
          float={view.float?.()}
        />
      </Show>
      <Show
        when={failed()}
        fallback={
          <Dynamic
            component={props.views[pane.app ?? ""] ?? NoView}
            pane={pane}
            port={watched}
            active={view.active()}
            bar={bar}
            useBar={setBarUsed}
            outside={props.outside}
            context={props.context}
            discardAsked={props.discardAsked}
            sidebar={view.sidebar}
            focusRef={(f) => {
              focusView = f;
              // 前に出していたものからフォーカスを受け継ぐ
              if (f && document.activeElement === cell) f();
            }}
            closeRef={(close) => props.closeRef?.(close)}
            onDrawn={() => view.onDrawn()}
            onTitle={setTitle}
          />
        }
      >
        {(end) => (
          <div class={styles.failed} role="alert">
            <p>{T("app.failed", { app: pane.app ?? "" })}</p>
            <Button
              variant="primary"
              onClick={() => {
                // 押したボタンが消えるので、キーを新しい部品に渡せるようにする
                cell.focus();
                setBarUsed(false);
                setFailed(undefined);
              }}
            >
              {T("button.restartApp")}
            </Button>
            <Button onClick={() => props.onClose()}>{T("button.close")}</Button>
            <Show when={end().error}>{(why) => <pre>{why()}</pre>}</Show>
          </div>
        )}
      </Show>
    </div>
  );
}
