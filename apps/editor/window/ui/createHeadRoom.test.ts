import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { it } from "node:test";

import type { View } from "../features/wire.ts";
import type { PlacedText } from "./context.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createRoot, createSignal } = await import("solid-js");
const { createHeadRoom } = await import("./createHeadRoom.ts");

const file = (key: string) => ({ kind: "text", key, id: key }) as View;

/** 先頭が top px の所に見えている文章。 */
function placed(top: number) {
  let moved = () => {};
  const surface = {
    seen: { top },
    follow: (f: () => void) => ((moved = f), () => (moved = () => {})),
  };
  return {
    text: { surface } as unknown as PlacedText,
    scroll(to: number) {
      surface.seen.top = to;
      moved();
    },
  };
}

it("箱を重ねた区画の先頭が見えたら上に空け、箱を閉じるまで空けておく", () => {
  const a = placed(280);
  const texts: Record<string, PlacedText> = { a: a.text, b: placed(0).text };
  const [main, setMain] = createSignal<View | null>(file("a"));
  const { headRoom, setHeadBox, dispose } = createRoot((dispose) => ({
    ...createHeadRoom(main, (key) => texts[key]),
    dispose,
  }));
  a.scroll(0);
  assert.equal(headRoom(), 0, "箱が無い");
  a.scroll(280);
  setHeadBox(60);
  assert.equal(headRoom(), 0, "途中を見ている");
  a.scroll(0);
  assert.equal(headRoom(), 60);
  a.scroll(700);
  assert.equal(headRoom(), 60, "一致を渡り歩いても、揺らさない");
  setHeadBox(74);
  assert.equal(headRoom(), 74, "箱が高くなった");
  setMain(file("b"));
  assert.equal(headRoom(), 74, "替わった文章も、先頭が見えている");
  setMain(file("a"));
  assert.equal(headRoom(), 0, "替わった文章は、途中を見ている");
  setHeadBox(0);
  a.scroll(0);
  assert.equal(headRoom(), 0, "閉じた");
  dispose();
});
