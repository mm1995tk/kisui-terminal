// Detached Window の、内蔵ブラウザのページの Pane（#608・#753）。ページそのもの（子の webview）は pages.ts が、ここの四角に重ねる。
// URL バーなどの部品は、まだ無い（Main Window にある）。
import { createEffect, onCleanup, onMount, Show, type JSX } from "solid-js";

import type { PaneView } from "../../panes/app.ts";
import {
  MIN_ROOM,
  OVERLAY_SELECTORS,
  PAGE_INSET,
  pageRadius,
  type Bounds,
} from "#apps/browser/ui/overlay.ts";
import { PageAskBar } from "#apps/browser/ui/PageAskBar.tsx";
import { PageGround } from "#apps/browser/ui/PageGround.tsx";
import type { DetachedPages } from "./pages.ts";

/** 内蔵ブラウザのタブ id のページを出す Pane。 */
export function PagePane(props: {
  id: string;
  view: PaneView;
  pages: DetachedPages;
  /** この Window にはこのページだけか（Window いっぱいに出す。並べているときは、丸い角と縁の線の内側に置く） */
  alone: () => boolean;
  /** Dialog の間など、ページを隠すか */
  covered: () => boolean;
}): JSX.Element {
  // Pane が出ている間、タブは同じ
  const { id, view, pages } = props;
  let el!: HTMLDivElement;
  const rect = (): Bounds | undefined => {
    if (view.hidden() || props.covered()) return undefined;
    const r = el.getBoundingClientRect();
    const inset = props.alone() ? 0 : PAGE_INSET;
    // ページの問いの帯が出ていれば、ページはその下から
    const bar = el.querySelector(OVERLAY_SELECTORS.top);
    const top = bar ? bar.getBoundingClientRect().bottom : r.top + inset;
    const h = r.bottom - inset - top;
    if (bar && h < MIN_ROOM) return undefined;
    return {
      x: r.left + inset,
      y: top,
      w: Math.max(0, r.width - inset * 2),
      h: Math.max(0, h),
    };
  };
  onMount(() => {
    onCleanup(pages.add(id, rect, () => (props.alone() ? 0 : pageRadius())));
    view.focusRef(() => pages.focus(id));
    onCleanup(() => view.focusRef(undefined));
  });
  createEffect(() => {
    if (!view.active()) pages.leave(id);
  });
  return (
    <div
      class="pane detached-page"
      ref={el}
      hidden={view.hidden()}
      data-active={view.active() ? "" : undefined}
      style={view.place()}
      onMouseDown={view.onFocus}
    >
      <PageGround
        color={props.covered() ? undefined : pages.ground(id)}
        alone={props.alone()}
      />
      <Show when={pages.ask(id)} keyed>
        {(ask) => (
          <PageAskBar
            ask={ask}
            onAnswer={(a) => pages.answerAsk(id, a)}
            onGone={pages.askGone}
            focusRef={(f) => pages.setAskFocus(id, f)}
          />
        )}
      </Show>
    </div>
  );
}
