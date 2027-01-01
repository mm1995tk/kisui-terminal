import { createEffect, on } from "solid-js";

import type { ToEditor } from "../../schema/wire.ts";

/** 変更を捨てて閉じてよいかを kisui が聞いている間かを、shj に知らせる（その間、shj は自動で保存しない）。 */
export interface DiscardAsked {
  /** attach を送った。shj は、聞いていないと思っている */
  attached(): void;
  /**
   * この画面が外れる前に、最後に送るもの。聞き終わったことを知らせる画面がもう無いので、聞いている途中でも、終わったことにする
   * （しないと、別の Tab に移った後の shj が、自動で保存しないままになる）。聞き終わったのと外れるのが続けて起きると、send した分は
   * 送る前に捨てられるので、つないでから一度でも聞いていれば、いつも返す（2 度届いても害は無い）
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
  /** 最後の attach の後に、聞いていると一度でも知らせたか */
  let everTold = false;
  const tell = (now: boolean) => {
    if (now === told) return;
    told = now;
    everTold ||= now;
    send({ t: "discardAsked", on: now });
  };
  createEffect(on(asked, tell, { defer: true }));
  return {
    attached: () => {
      told = false;
      everTold = false;
      tell(asked());
    },
    last: () => (everTold ? [{ t: "discardAsked", on: false }] : []),
  };
}
