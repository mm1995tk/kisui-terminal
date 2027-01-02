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

  const el = {} as HTMLElement;

  const side = (name = ""): PaneSide => ({ name: () => name, focus() {} });
  const NOWHERE = () => new Map<string, Rect>();

  test("サイドバーに出すのは 1 つの Pane のもの。キーを向けている Pane に無ければ、最後に出していたもの", () => {
    const { dispose, setActive, setIds, seen, drawnIn, a, c } = createRoot(
      (dispose) => {
        const [active, setActive] = createSignal<string | undefined>("a");
        const [ids, setIds] = createSignal(["a", "b", "c"]);
        const seen: (PaneSide | undefined)[] = [];
        const sides = createPaneSides(
          {
            place: () => el,
            closed: () => false,
            open() {},
            leave() {},
            onSide: (s) => void seen.push(s?.side),
          },
          active,
          ids,
          NOWHERE,
        );
        const drawnIn: Record<string, unknown> = {};
        const [a, b, c] = [sides.of("a"), sides.of("b"), sides.of("c")];
        createEffect(() => (drawnIn.a = a.place()));
        createEffect(() => (drawnIn.b = b.place()));
        createEffect(() => (drawnIn.c = c.place()));
        return { dispose, setActive, setIds, seen, drawnIn, a, c };
      },
    );
    const sideA = side();
    const sideC = side();
    const shows = (side: PaneSide | undefined, id: string | undefined) => {
      expect(seen.at(-1)).toBe(side);
      for (const x of ["a", "b", "c"])
        expect(drawnIn[x], x).toBe(x === id ? el : undefined);
    };

    shows(undefined, undefined);
    a.offer(sideA);
    c.offer(sideC);
    shows(sideA, "a");
    setActive("b"); // ターミナルのように、出すものの無い Pane
    shows(sideA, "a");
    setActive("c");
    shows(sideC, "c");
    setActive("b");
    shows(sideC, "c");
    c.offer(undefined); // 閉じた
    shows(sideA, "a");
    setIds(["b"]); // 別の Tab
    shows(undefined, undefined);
    setIds(["a", "b", "c"]);
    shows(sideA, "a");
    a.offer(undefined);
    shows(undefined, undefined);
    dispose();
  });

  test("サイドバーを閉じたことと、別の Pane のものが出たことは、描く場所が無くなっても見分けられる", () => {
    createRoot((dispose) => {
      const [active, setActive] = createSignal<string | undefined>("a");
      const [closed, setClosed] = createSignal(false);
      const sides = createPaneSides(
        {
          place: () => (closed() ? undefined : el),
          closed,
          open: () => void setClosed(false),
          leave() {},
          onSide() {},
        },
        active,
        () => ["a", "b"],
        NOWHERE,
      );
      const [a, b] = [sides.of("a"), sides.of("b")];
      a.offer(side());
      b.offer(side());

      setActive("b");
      expect(a.place()).toBeUndefined();
      expect(a.closed()).toBe(false);
      setClosed(true);
      expect(b.place()).toBeUndefined();
      expect([a.closed(), b.closed()]).toStrictEqual([true, true]);
      b.open();
      expect([a.closed(), b.place()]).toStrictEqual([false, el]);
      dispose();
    });
  });

  test("並びの場所は、出すものを持つ Pane が、同じ Tab に 2 つ以上あるときだけ渡す", () => {
    const rects = new Map(
      ["a", "b", "c"].map((id, i) => [id, { x: i / 3, y: 0, w: 1 / 3, h: 1 }]),
    );
    let shown: ShownSide | undefined;
    const { dispose, setActive, setIds, sides } = createRoot((dispose) => {
      const [active, setActive] = createSignal<string | undefined>("a");
      const [ids, setIds] = createSignal([...rects.keys()]);
      const sides = createPaneSides(
        {
          place: () => el,
          closed: () => false,
          open() {},
          leave() {},
          onSide: (s) => (shown = s),
        },
        active,
        ids,
        () => rects,
      );
      return { dispose, setActive, setIds, sides };
    });
    const at = () => [shown?.pane, shown?.among];

    sides.of("a").offer(side());
    expect(at()).toStrictEqual(["a", undefined]); // ほかは、ターミナルなど
    sides.of("c").offer(side());
    expect(at()).toStrictEqual(["a", rects]);
    setActive("c");
    expect(at()).toStrictEqual(["c", rects]);
    setActive("b"); // 出すものの無い Pane へ移っても、出しているものの Pane のまま
    expect(at()).toStrictEqual(["c", rects]);
    setIds(["b", "c"]); // a は、別の Tab のもの
    expect(at()).toStrictEqual(["c", undefined]);
    dispose();
  });
}
