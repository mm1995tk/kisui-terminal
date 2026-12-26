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
