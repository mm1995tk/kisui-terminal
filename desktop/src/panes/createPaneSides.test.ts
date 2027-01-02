import { expect, test } from "vitest";

import type { PaneSide } from "./app.ts";
import type { ShownSide } from "./createPaneSides.ts";
import type { Rect } from "./tree.ts";

const el = {} as HTMLElement;

const { createEffect, createRoot, createSignal } = await import("solid-js");
const { createPaneSides } = await import("./createPaneSides.ts");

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
