// キャラクターの見本。
import type { Mascot, MascotScene } from "#desktop/features/mascot/mascot.ts";

/** コマが frames の場面 */
export const scene = (
  frames: string[],
  o: Partial<MascotScene> = {},
): MascotScene => ({ frames, frameMs: 100, loop: true, speed: 90, ...o });

/** 運ぶ場面だけがあるキャラクター */
export const mascot = (o: Partial<Mascot> = {}): Mascot => ({
  peek: null,
  carry: scene(["w1", "w2"]),
  sigh: null,
  rest: [],
  restAfterMs: 3000,
  bye: [],
  push: null,
  ...o,
});
