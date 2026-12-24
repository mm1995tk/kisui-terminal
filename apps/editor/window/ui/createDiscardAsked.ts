import { createEffect, on } from "solid-js";

import type { ToEditor } from "../features/wire.ts";

/** 変更を捨てて閉じてよいかを kisui が聞いている間かを、shj に知らせる（その間、shj は自動で保存しない）。 */
export interface DiscardAsked {
  /** attach を送った。shj は、聞いていないと思っている */
  attached(): void;
  /**
   * この画面が外れる前に、最後に送るもの。聞き終わったことを知らせる画面がもう無いので、聞いている途中でも、終わったことにする
   * （しないと、別の Tab に移った後の shj が、自動で保存しないままになる）
   */
  last(): readonly ToEditor[];
}

/** asked が変わるたびに send で知らせる。Solid の部品の中で呼ぶ。 */
export function createDiscardAsked(
  asked: () => boolean,
  send: (m: ToEditor) => void,
): DiscardAsked {
  /** shj に、聞いていると知らせてあるか */
  let told = false;
  const tell = (now: boolean) => {
    if (now === told) return;
    told = now;
    send({ t: "discardAsked", on: now });
  };
  createEffect(on(asked, tell, { defer: true }));
  return {
    attached: () => {
      told = false;
      tell(asked());
    },
    last: () => (told ? [{ t: "discardAsked", on: false }] : []),
  };
}
