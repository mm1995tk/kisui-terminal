import { expect, it } from "vitest";

import type { PlacedText } from "./context.ts";

const { createRoot, createSignal } = await import("solid-js");
const { createHeadRoom } = await import("./createHeadRoom.ts");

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
  const b = placed(0);
  const [text, setText] = createSignal<PlacedText>(a.text);
  const { headRoom, setHeadBox, dispose } = createRoot((dispose) => ({
    ...createHeadRoom(text),
    dispose,
  }));
  a.scroll(0);
  expect(headRoom(), "箱が無い").toBe(0);
  a.scroll(280);
  setHeadBox(60);
  expect(headRoom(), "途中を見ている").toBe(0);
  a.scroll(0);
  expect(headRoom()).toBe(60);
  a.scroll(700);
  expect(headRoom(), "一致を渡り歩いても、揺らさない").toBe(60);
  setHeadBox(74);
  expect(headRoom(), "箱が高くなった").toBe(74);
  setText(b.text);
  expect(headRoom(), "替わった文章も、先頭が見えている").toBe(74);
  setText(a.text);
  expect(headRoom(), "替わった文章は、途中を見ている").toBe(0);
  setHeadBox(0);
  a.scroll(0);
  expect(headRoom(), "閉じた").toBe(0);
  dispose();
});
