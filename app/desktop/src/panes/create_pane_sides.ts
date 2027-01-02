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

if (import.meta.vitest) {
  const { expect, test } = import.meta.vitest;
  const { createRoot } = await import("solid-js");

  /** サイドバーの、描く場所の要素 */
  const el = {} as HTMLElement;
  const side = (): PaneSide => ({ name: () => "", focus() {} });

  /** 左から a・b・c の Pane を並べた Tab。キーは a に向いている */
  function setup() {
    const all = ["a", "b", "c"];
    const rects = new Map(
      all.map((id, i) => [id, { x: i / 3, y: 0, w: 1 / 3, h: 1 }]),
    );
    const [active, setActive] = createSignal<string | undefined>("a");
    const [ids, setIds] = createSignal(all);
    const [closed, setClosed] = createSignal(false);
    let shown: ShownSide | undefined;
    const sides = createRoot(() =>
      createPaneSides(
        {
          place: () => (closed() ? undefined : el),
          closed,
          open: () => void setClosed(false),
          leave() {},
          onSide: (s) => (shown = s),
        },
        active,
        ids,
        () => rects,
      ),
    );
    return {
      ...{ rects, setActive, setIds, setClosed },
      shown: () => shown,
      of: Object.fromEntries(all.map((id) => [id, sides.of(id)])),
      /** 描く場所をもらっている Pane */
      drawn: () => all.filter((id) => sides.of(id).place()),
    };
  }

  test("サイドバーに出すのは 1 つの Pane のもの。キーを向けている Pane に無ければ、最後に出していたもの", () => {
    const s = setup();
    const [sideA, sideC] = [side(), side()];
    const shows = (side: PaneSide | undefined, id?: string) => {
      expect(s.shown()?.side).toBe(side);
      expect(s.drawn()).toStrictEqual(id ? [id] : []);
    };

    shows(undefined);
    s.of.a!.offer(sideA);
    s.of.c!.offer(sideC);
    shows(sideA, "a");
    s.setActive("b"); // ターミナルのように、出すものの無い Pane
    shows(sideA, "a");
    s.setActive("c");
    shows(sideC, "c");
    s.setActive("b");
    shows(sideC, "c");
    s.of.c!.offer(undefined); // 閉じた
    shows(sideA, "a");
    s.setIds(["b"]); // 別の Tab
    shows(undefined);
    s.setIds(["a", "b", "c"]);
    shows(sideA, "a");
    s.of.a!.offer(undefined);
    shows(undefined);
  });

  test("サイドバーを閉じたことと、別の Pane のものが出たことは、描く場所が無くなっても見分けられる", () => {
    const s = setup();
    const [a, b] = [s.of.a!, s.of.b!];
    a.offer(side());
    b.offer(side());

    s.setActive("b");
    expect([a.place(), a.closed()]).toStrictEqual([undefined, false]);
    s.setClosed(true);
    expect([b.place(), b.closed(), a.closed()]).toStrictEqual([
      undefined,
      true,
      true,
    ]);
    b.open();
    expect([b.place(), a.closed()]).toStrictEqual([el, false]);
  });

  test("並びの場所は、出すものを持つ Pane が、同じ Tab に 2 つ以上あるときだけ渡す", () => {
    const s = setup();
    const at = () => [s.shown()?.pane, s.shown()?.among];

    s.of.a!.offer(side());
    expect(at()).toStrictEqual(["a", undefined]); // ほかは、ターミナルなど
    s.of.c!.offer(side());
    expect(at()).toStrictEqual(["a", s.rects]);
    s.setActive("c");
    expect(at()).toStrictEqual(["c", s.rects]);
    s.setActive("b"); // 出すものの無い Pane へ移っても、出しているものの Pane のまま
    expect(at()).toStrictEqual(["c", s.rects]);
    s.setIds(["b", "c"]); // a は、別の Tab のもの
    expect(at()).toStrictEqual(["c", undefined]);
  });
}
