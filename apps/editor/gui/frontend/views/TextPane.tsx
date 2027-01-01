import { createEffect, on, onCleanup, onMount, Show, type JSX } from "solid-js";

import type { TextView } from "../../schema/wire.ts";
import { useEditorUi } from "./context.ts";
import { trackPointer } from "./pointer.ts";
import { StartPage } from "./StartPage.tsx";
import { TextSurface } from "./textSurface.ts";

/** 区画の中の文章。行の描き方とスクロールは TextSurface が受け持つ。view.key は変わらないものとする。 */
export function TextPane(props: {
  view: TextView;
  /** 出来た画面を受け取る（差分の左右をつなぐ） */
  ref?: (s: TextSurface | undefined) => void;
}): JSX.Element {
  const ui = useEditorUi();
  const key = props.view.key ?? "";
  let host!: HTMLDivElement;
  let scroll!: HTMLDivElement;
  let body!: HTMLDivElement;
  let gutter!: HTMLDivElement;
  let vbar!: HTMLDivElement;
  let hbar!: HTMLDivElement;

  onMount(() => {
    const surface = new TextSurface({
      key,
      els: { scroll, body, gutter, vbar, hbar },
      cell: ui.cell,
      store: ui.store,
      view: props.view,
      colors: ui.spans().colors,
      send: ui.send,
    });
    surface.linesChanged(false);
    const last = ui.lastPosition(key);
    if (last) surface.startAt(last);
    onCleanup(() => surface.dispose());
    const ro = new ResizeObserver(([e]) => {
      surface.resized(e!.contentRect.width, e!.contentRect.height);
      ui.moved();
    });
    ro.observe(scroll);
    onCleanup(() => ro.disconnect());

    let box: { at: number; box: ReturnType<typeof measure> } | undefined;
    const measure = () => {
      const r = ui.root().getBoundingClientRect();
      const h = host.getBoundingClientRect();
      return {
        left: h.left - r.left,
        top: h.top - r.top,
        right: h.right - r.left,
        bottom: h.bottom - r.top,
      };
    };
    onCleanup(
      ui.place(key, {
        surface,
        box: () => {
          const at = ui.layout();
          if (box?.at !== at) box = { at, box: measure() };
          return box.box;
        },
      }),
    );
    onCleanup(trackPointer(scroll, surface, ui));
    props.ref?.(surface);
    onCleanup(() => props.ref?.(undefined));
    createEffect(
      on(
        () => props.view,
        (v) => surface.setView(v),
        { defer: true },
      ),
    );
    createEffect(
      on(ui.spans, (s) => surface.setColors(s.colors), { defer: true }),
    );
  });

  return (
    <div
      class="ed-text"
      ref={host}
      data-bar={props.view.bar ? "" : undefined}
      data-start={props.view.start ? "" : undefined}
    >
      <div class="ed-scroll" ref={scroll}>
        <div class="ed-body" ref={body}>
          <div class="ed-gutter" ref={gutter} />
        </div>
      </div>
      <Show when={props.view.start}>{(s) => <StartPage start={s()} />}</Show>
      <div class="ed-vbar" ref={vbar} hidden={!props.view.bar} />
      <div class="ed-hbar" ref={hbar} />
    </div>
  );
}
