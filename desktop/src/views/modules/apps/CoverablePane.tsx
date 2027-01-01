import {
  children,
  createEffect,
  createSignal,
  onCleanup,
  onMount,
  Show,
  type Component,
  type JSX,
} from "solid-js";

import type { PaneView } from "../../../panes/app.ts";
import type { PaneMachine } from "../../../features/sessions/paneMachine.ts";
import type { PaneProgram } from "../../../features/serve-panes/program.ts";
import type { UrlClick } from "../../../features/urlOpen.ts";
import type { ExtraPane } from "../../../infrastructure/rpc/protocol.ts";
import { ProgramPane } from "./ProgramPane.tsx";
import type { ProgramOutside, ProgramViewProps } from "./programView.ts";

/**
 * プログラム（ターミナル）のペイン。その場所に App を出している間（ExtraPane.over）は、プログラムの代わりに App を描く。
 * プログラムは、外さずに同じ場所に隠しておく（大きさはペインに合い続け、戻ったときに、すぐ続きが見える）。キーは、出している方に向ける。
 *
 * 最初の画面が出たと知らせる（view.onDrawn）のは、見えている方が描けたとき。App を出して始まったペインでは、隠れているプログラムは
 * 見えるものが全部描けてから作る：長い scrollback の書き出しが、同じ接続で先に届いて、見えるものを待たせないように。
 */
export function CoverablePane(props: {
  /** プログラムを描く部品 */
  app: Component<ProgramViewProps>;
  program: PaneProgram;
  view: PaneView;
  machine: PaneMachine | undefined;
  name: string | undefined;
  proxied: boolean | undefined;
  outside: ProgramOutside;
  onUrl: ((click: UrlClick) => void) | undefined;
  onFront: () => void;
  /** このプログラムの場所に出している App */
  cover: ExtraPane | undefined;
  renderCover: (pane: ExtraPane, view: PaneView) => JSX.Element;
}): JSX.Element {
  // view は、このペインが無くなるまで替わらない
  const { view } = props;
  let focusProgram: (() => void) | undefined;
  let focusCover: (() => void) | undefined;
  const focus = () => (focusCover ?? focusProgram)?.();
  view.focusRef(focus);
  onCleanup(() => view.focusRef(undefined));

  /** プログラムのペインを作ったか。作ったら、ペインが無くなるまで外さない */
  const [made, setMade] = createSignal(!props.cover);
  const [coverDrawn, setCoverDrawn] = createSignal(false);
  createEffect(() => {
    if (!props.cover || (coverDrawn() && view.settled())) setMade(true);
  });
  /** プログラムが、最初の画面を描けたか */
  const [programDrawn, setProgramDrawn] = createSignal(false);
  const program = children(() => (
    <Show when={made()}>
      <ProgramPane
        app={props.app}
        program={props.program}
        view={{
          ...view,
          place: () =>
            props.cover
              ? { ...view.place(), visibility: "hidden" }
              : view.place(),
          focusRef: (f) => (focusProgram = f),
          onDrawn: () => {
            setProgramDrawn(true);
            if (!props.cover) view.onDrawn();
          },
        }}
        machine={props.machine}
        name={props.name}
        proxied={props.proxied}
        outside={props.outside}
        onUrl={props.onUrl}
        onFront={props.onFront}
      />
    </Show>
  ));
  /** drawn の中に、キーを向けているか */
  const typingIn = (drawn: ReturnType<typeof children>) =>
    drawn
      .toArray()
      .some((el) => el instanceof Node && el.contains(document.activeElement));

  function Cover(p: { pane: ExtraPane }): JSX.Element {
    // キーがプログラムに向いているときに出したら App に、App に向いているときに無くなったらプログラムに、キーを移す
    const typing = typingIn(program);
    const drawn = children(() =>
      props.renderCover(p.pane, {
        ...view,
        focusRef: (f) => (focusCover = f),
        onDrawn: () => {
          view.onDrawn();
          setCoverDrawn(true);
        },
      }),
    );
    onMount(() => typing && focus());
    onCleanup(() => {
      focusCover = undefined;
      // App が描く前に無くなった。プログラムがもう描けていれば、それを見せる
      if (programDrawn()) view.onDrawn();
      if (typingIn(drawn)) queueMicrotask(focus);
    });
    return <>{drawn()}</>;
  }
  return (
    <>
      {program()}
      <Show when={props.cover} keyed>
        {(pane) => <Cover pane={pane} />}
      </Show>
    </>
  );
}
