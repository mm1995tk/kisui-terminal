// Pane の中身がサイドバーに出すもののうち、どの Pane のものを出すかを選ぶ（PaneGrid が使う）。
import {
  createEffect,
  createMemo,
  createSignal,
  onCleanup,
  type Accessor,
} from "solid-js";

import type { PaneSide, PaneSidebar } from "./app.ts";
import type { Rect } from "./tree.ts";

/** サイドバーに出しているもの。 */
export interface ShownSide {
  readonly side: PaneSide;
  /** 出しているものの Pane の id */
  readonly pane: string;
  /**
   * 出している Tab の Pane の場所（id → 並びの中の割合。並びの順）。同じ Tab に、サイドバーに出すものを持つ Pane がほかに無ければ、
   * 見分ける相手がいないので undefined
   */
  readonly among: ReadonlyMap<string, Rect> | undefined;
}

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
  onSide(shown: ShownSide | undefined): void;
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
  /** 出している Tab の Pane の場所 */
  rects: Accessor<ReadonlyMap<string, Rect>>,
): PaneSides {
  const [sides, setSides] = createSignal<ReadonlyMap<string, PaneSide>>(
    new Map(),
  );
  /** 出している Tab の Pane のうち、出すものを持つもの */
  const having = createMemo(() => ids().filter((id) => sides().has(id)));
  /** サイドバーに出している Pane */
  const shown = createMemo<string | undefined>(
    (was) =>
      [active(), was].find((id) => id !== undefined && having().includes(id)) ??
      having()[0],
  );
  createEffect(() => {
    const pane = shown();
    const side = pane === undefined ? undefined : sides().get(pane);
    host.onSide(
      pane !== undefined && side
        ? { side, pane, among: having().length > 1 ? rects() : undefined }
        : undefined,
    );
  });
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
