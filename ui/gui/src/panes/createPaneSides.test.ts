import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { test } from "node:test";

import type { PaneSide } from "./app.ts";

const el = {} as HTMLElement;

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createEffect, createRoot, createSignal } = await import("solid-js");
const { createPaneSides } = await import("./createPaneSides.ts");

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
          onSide: (s) => void seen.push(s),
        },
        active,
        ids,
      );
      const drawnIn: Record<string, unknown> = {};
      const [a, b, c] = [sides.of("a"), sides.of("b"), sides.of("c")];
      createEffect(() => (drawnIn.a = a.place()));
      createEffect(() => (drawnIn.b = b.place()));
      createEffect(() => (drawnIn.c = c.place()));
      return { dispose, setActive, setIds, seen, drawnIn, a, c };
    },
  );
  const sideA = { focus() {} };
  const sideC = { focus() {} };
  const shows = (side: PaneSide | undefined, id: string | undefined) => {
    assert.equal(seen.at(-1), side);
    for (const x of ["a", "b", "c"])
      assert.equal(drawnIn[x], x === id ? el : undefined, x);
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
    );
    const [a, b] = [sides.of("a"), sides.of("b")];
    a.offer({ focus() {} });
    b.offer({ focus() {} });

    setActive("b");
    assert.equal(a.place(), undefined);
    assert.equal(a.closed(), false);
    setClosed(true);
    assert.equal(b.place(), undefined);
    assert.deepEqual([a.closed(), b.closed()], [true, true]);
    b.open();
    assert.deepEqual([a.closed(), b.place()], [false, el]);
    dispose();
  });
});
