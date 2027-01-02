// App のペインの枠。別のプロセスで動く App（AppPane）、Tab に置く App（TabAppPane）、ファイル（FileAppPane）。後の 2 つは、同じ枠（AppFrame）を使う。
import {
  createEffect,
  createMemo,
  createSignal,
  onCleanup,
  onMount,
  Show,
  type JSX,
  type Component,
} from "solid-js";
import { Dynamic } from "solid-js/web";

import { DRAWN_TIMEOUT_MS, type PaneView } from "../../../panes/app.ts";
import type {
  AppEnd,
  AppPort,
  CloseAnswer,
} from "../../../features/apps/port.ts";
import type { PaneMachine } from "../../../features/sessions/pane_machine.ts";
import { T } from "../../../i18n/index.ts";
import type { ExtraPane } from "../../../infrastructure/rpc/protocol.ts";
import { Button } from "#support/ui/components/button/button.tsx";
import type { AppOutside, AppViewProps, AppViews } from "./view.ts";
import { PaneHead } from "../pane_head/pane_head.tsx";
import { pressedBar } from "./bar_press.ts";
import frameStyles from "./app_frame.module.css";
import appStyles from "./app_pane.module.css";
import type { FileAppProps } from "./file_app.ts";
import type { TabAppKind, TabAppProps } from "./tab_app.ts";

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
      class={`pane ${appStyles.app}`}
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
          <div class={appStyles.failed} role="alert">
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

/** 枠の中の App に渡す口。 */
interface FrameApp {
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
      class={`pane ${frameStyles.pane}`}
      style={view.place()}
      hidden={view.hidden()}
      data-active={view.active() ? "" : undefined}
      data-float={view.float?.() ? "" : undefined}
      data-place={props.kind}
      ref={frame}
      onFocusIn={() => view.onFocus()}
      // mousedown では遅い。画像を引く操作（image_zoom.ts）は pointerdown を止めるので、mousedown も focusin も来ない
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
      <div class={frameStyles.body}>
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

/** Tab に置く App の Pane。枠の中の App に、サイドバーの場所も渡す。 */
export function TabAppPane(props: {
  app: Component<TabAppProps>;
  /** Tab の中身の種類 */
  kind: TabAppKind;
  id: string;
  view: PaneView;
  /** TabAppProps の context と同じ */
  context: TabAppProps["context"];
  /** 帯に出すマシン。見分ける相手がいなければ undefined */
  machine: PaneMachine | undefined;
  /** 通信を記録しているか（帯に印を出す） */
  proxied?: boolean;
}): JSX.Element {
  return (
    <AppFrame
      kind={props.kind}
      view={props.view}
      machine={props.machine}
      proxied={props.proxied}
    >
      {(app) => (
        <Dynamic
          component={props.app}
          id={props.id}
          bar={app.bar}
          useBar={app.useBar}
          context={props.context}
          sidebar={props.view.sidebar}
          focusRef={app.focusRef}
        />
      )}
    </AppFrame>
  );
}

/** ファイルのペイン（動画・画像・PDF）。中と、帯のファイルの名前と × は、App の部品が描く。 */
export function FileAppPane(
  props: {
    app: Component<FileAppProps>;
    view: PaneView;
    /** 帯に出すマシン。見分ける相手がいなければ undefined */
    machine: PaneMachine | undefined;
  } & Pick<FileAppProps, "pane" | "read" | "context" | "onClose" | "onLeave">,
): JSX.Element {
  return (
    <AppFrame kind={props.pane.kind} view={props.view} machine={props.machine}>
      {(app) => (
        <Dynamic
          component={props.app}
          pane={props.pane}
          read={props.read}
          bar={app.bar}
          context={props.context}
          hidden={props.view.hidden() || props.view.behind()}
          onClose={props.onClose}
          onLeave={props.onLeave}
          focusRef={app.focusRef}
        />
      )}
    </AppFrame>
  );
}
