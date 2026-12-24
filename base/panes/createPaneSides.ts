// Pane の中身がサイドバーに出すもののうち、キーを向けている Pane のものを選ぶ（PaneGrid が使う）。
import { createEffect, createSignal, onCleanup, type Accessor } from "solid-js";

import type { PaneSide, PaneSidebar } from "./app.ts";

/** Pane の中身がサイドバーに出すものの置き場。サイドバーのある画面が渡す。 */
export interface SidebarHost {
  /** 描く場所の要素。サイドバーを閉じている間は undefined */
  place: Accessor<HTMLElement | undefined>;
  /** 閉じているサイドバーを開く */
  open(): void;
  /** キーを向けている Pane が出すものが替わった。無ければ undefined */
  onSide(side: PaneSide | undefined): void;
}

/** createPaneSides が返す持ち物。 */
export interface PaneSides {
  /** Pane id の中身に渡す口 */
  of(id: string): PaneSidebar;
}

/** サイドバーに出すものの持ち物を作る。active は、キーを向けている Pane の id。 */
export function createPaneSides(
  host: SidebarHost,
  active: Accessor<string | undefined>,
): PaneSides {
  const [sides, setSides] = createSignal<ReadonlyMap<string, PaneSide>>(
    new Map(),
  );
  createEffect(() => host.onSide(sides().get(active() ?? "")));
  onCleanup(() => host.onSide(undefined));
  return {
    of: (id) => ({
      offer: (side) =>
        setSides((was) => {
          if (was.get(id) === side) return was;
          const next = new Map(was);
          if (side) next.set(id, side);
          else next.delete(id);
          return next;
        }),
      place: () => (active() === id ? host.place() : undefined),
      open: () => host.open(),
    }),
  };
}
