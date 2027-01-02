import {
  createComputed,
  createEffect,
  createMemo,
  createSignal,
  on,
  onCleanup,
  type Accessor,
} from "solid-js";

import type { PlacedText } from "./context.ts";

/**
 * 今いる区画の上に空ける高さ（px）。区画に重ねた検索の箱が、文章の先頭の行を隠したままにしないためのもの。
 * text（今いる文章）の先頭が見えたときに空け、箱を閉じるまで空けておく（一致を渡り歩く間に、文章を上下に揺らさない）。
 */
export function createHeadRoom(text: Accessor<PlacedText | undefined>): {
  headRoom: Accessor<number>;
  setHeadBox: (px: number) => void;
} {
  /** 重ねた箱の下の端まで（px）。箱が無ければ 0 */
  const [box, setHeadBox] = createSignal(0);
  const [met, setMet] = createSignal(false);
  const open = createMemo(() => box() > 0);
  const active = createMemo(text);
  createComputed(on([open, active], () => setMet(false)));
  createEffect(() => {
    const t = active();
    if (!open() || !t) return;
    const look = () => {
      if (t.surface.seen.top < 1) setMet(true);
    };
    look();
    onCleanup(t.surface.follow(look));
  });
  return { headRoom: () => (met() ? box() : 0), setHeadBox };
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { createRoot } = await import("solid-js");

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
}
