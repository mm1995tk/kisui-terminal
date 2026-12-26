import { children, onCleanup, onMount, Show, type JSX } from "solid-js";
import type { UrlClick } from "coneko-term";

import type { PaneView } from "#base/panes/app.ts";
import type { PaneMachine } from "#gui/features/sessions/paneMachine.ts";
import type { ExtraPane } from "#gui/infrastructure/rpc/protocol.ts";
import type { TermLink } from "../features/link.ts";
import { TerminalView } from "./TerminalView.tsx";

/**
 * ターミナルのペイン。ターミナルの場所に App を出している間（ExtraPane.over）は、ターミナルの代わりに App を描く。
 * ターミナルは、外さずに同じ場所に隠しておく（大きさはペインに合い続け、戻ったときに、すぐ続きが見える）。キーは、出している方に向ける。
 */
export function CoverableTerminal(props: {
  link: TermLink;
  view: PaneView;
  machine: PaneMachine | undefined;
  name: string | undefined;
  proxied: boolean | undefined;
  onUrl: ((click: UrlClick) => void) | undefined;
  /** このターミナルの場所に出している App */
  cover: ExtraPane | undefined;
  renderCover: (pane: ExtraPane, view: PaneView) => JSX.Element;
}): JSX.Element {
  // view は、このペインが無くなるまで替わらない
  const { view } = props;
  let focusTerminal: (() => void) | undefined;
  let focusCover: (() => void) | undefined;
  const focus = () => (focusCover ?? focusTerminal)?.();
  view.focusRef(focus);
  onCleanup(() => view.focusRef(undefined));

  const terminal = children(() => (
    <TerminalView
      link={props.link}
      active={view.active()}
      hidden={view.hidden()}
      leaving={view.leaving()}
      place={
        props.cover ? { ...view.place(), visibility: "hidden" } : view.place()
      }
      machine={props.machine}
      name={props.name}
      proxied={props.proxied}
      onFocus={view.onFocus}
      onUrl={props.onUrl}
      focusRef={(f) => (focusTerminal = f)}
      onDrawn={view.onDrawn}
    />
  ));
  /** drawn の中に、キーを向けているか */
  const typingIn = (drawn: ReturnType<typeof children>) =>
    drawn
      .toArray()
      .some((el) => el instanceof Node && el.contains(document.activeElement));

  function Cover(p: { pane: ExtraPane }): JSX.Element {
    // キーがターミナルに向いているときに出したら App に、App に向いているときに無くなったらターミナルに、キーを移す
    const typing = typingIn(terminal);
    const drawn = children(() =>
      props.renderCover(p.pane, {
        ...view,
        focusRef: (f) => (focusCover = f),
        onDrawn: () => {},
      }),
    );
    onMount(() => typing && focus());
    onCleanup(() => {
      focusCover = undefined;
      if (typingIn(drawn)) queueMicrotask(focus);
    });
    return <>{drawn()}</>;
  }
  return (
    <>
      {terminal()}
      <Show when={props.cover} keyed>
        {(pane) => <Cover pane={pane} />}
      </Show>
    </>
  );
}
