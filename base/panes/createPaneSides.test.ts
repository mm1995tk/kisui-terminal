import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { test } from "node:test";

import type { PaneSide } from "./app.ts";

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

test("サイドバーに出すのは、キーを向けている Pane のものだけ", () => {
  const { dispose, setActive, setPlace, seen, drawnIn, a } = createRoot(
    (dispose) => {
      const [active, setActive] = createSignal<string | undefined>("a");
      const [place, setPlace] = createSignal<HTMLElement>();
      const seen: (PaneSide | undefined)[] = [];
      const sides = createPaneSides(
        { place, open() {}, onSide: (s) => void seen.push(s) },
        active,
      );
      const drawnIn = { a: undefined as unknown, b: undefined as unknown };
      const a = sides.of("a");
      const b = sides.of("b");
      createEffect(() => (drawnIn.a = a.place()));
      createEffect(() => (drawnIn.b = b.place()));
      return { dispose, setActive, setPlace, seen, drawnIn, a };
    },
  );
  const el = {} as HTMLElement;
  const side = { focus() {} };

  a.offer(side);
  setPlace(el);
  assert.equal(seen.at(-1), side);
  assert.equal(drawnIn.a, el);
  assert.equal(drawnIn.b, undefined);

  setActive("b");
  assert.equal(seen.at(-1), undefined);
  assert.equal(drawnIn.a, undefined);
  assert.equal(drawnIn.b, el);

  setActive("a");
  assert.equal(seen.at(-1), side);
  a.offer(undefined);
  assert.equal(seen.at(-1), undefined);
  dispose();
});
