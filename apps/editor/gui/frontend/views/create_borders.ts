import { createSignal } from "solid-js";

import type { KeyValueStore } from "#desktop/features/key_value_store.ts";
import {
  askedShares,
  loadShares,
  moveShares,
  saveShares,
  type Shares,
} from "../features/borders.ts";
import type { EditorUi } from "./context.ts";

/** 境目の位置。動かすたびに store に記録する。 */
export interface Borders extends Pick<EditorUi, "shares" | "setShare"> {
  /** shj に頼まれた位置へ動かす。told は、shj に知らせる今の位置 */
  moveAsked(asked: Shares, told: Shares): void;
}

/** store に記録した境目の位置から始める。store が無ければ、決めた割合から始め、記録しない。Solid の片付けは要らない。 */
export function createBorders(store: KeyValueStore | undefined): Borders {
  const [shares, setShares] = createSignal(loadShares(store));
  const move = (to: Shares) => {
    const next = moveShares(shares(), to);
    setShares(next);
    saveShares(store, next);
  };
  return {
    shares,
    setShare: (b, share) => move({ [b]: share ?? 0 }),
    moveAsked: (asked, told) => move(askedShares(asked, told)),
  };
}
