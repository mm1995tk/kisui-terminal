// Pane の中身がサイドバーに出すもののうち、どの Pane のものを出すかを選ぶ（PaneGrid が使う）。
import {
  createEffect,
  createMemo,
  createSignal,
  onCleanup,
  type Accessor,
} from "solid-js";

import type { PaneSide, PaneSidebar } from "./app.ts";

/** Pane の中身がサイドバーに出すものの置き場。サイドバーのある画面が渡す。 */
export interface SidebarHost {
  /** 描く場所の要素。サイドバーを閉じている間は undefined */
  place: Accessor<HTMLElement | undefined>;
  /** サイドバーを閉じているか */
  closed: Accessor<boolean>;
  /** 閉じているサイドバーを開く */
  open(): void;
  /** 今の Pane にキーを戻す */
  leave(): void;
  /** 出すものが替わった。無ければ undefined */
  onSide(side: PaneSide | undefined): void;
}

/** createPaneSides が返す持ち物。 */
export interface PaneSides {
  /** Pane id の中身に渡す口 */
  of(id: string): PaneSidebar;
}

/**
 * サイドバーに出すものの持ち物を作る。出すのは、キーを向けている Pane のもの。その Pane に出すものが無ければ（ターミナルなど）、
 * 同じ Tab の Pane のうち、最後にキーを向けていたもの（まだ無ければ、並びの最初のもの）を出したままにする：エディタの隣の
 * ターミナルへ移っても、ファイルツリーが消えない。
 */
export function createPaneSides(
  host: SidebarHost,
  /** キーを向けている Pane の id */
  active: Accessor<string | undefined>,
  /** 出している Tab の Pane の id（並びの順） */
  ids: Accessor<readonly string[]>,
): PaneSides {
  const [sides, setSides] = createSignal<ReadonlyMap<string, PaneSide>>(
    new Map(),
  );
  /** サイドバーに出している Pane */
  const shown = createMemo<string | undefined>((was) => {
    const has = (id: string | undefined) =>
      id !== undefined && sides().has(id) && ids().includes(id);
    return [active(), was].find(has) ?? ids().find(has);
  });
  createEffect(() => host.onSide(sides().get(shown() ?? "")));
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
      place: () => (shown() === id ? host.place() : undefined),
      closed: () => host.closed(),
      open: () => host.open(),
      leave: () => host.leave(),
    }),
  };
}
