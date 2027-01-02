import { createSignal } from "solid-js";

import type { Changes } from "../features/store.ts";
import type { SavedScroll } from "../features/text_scroll.ts";
import type { EditorUi, PlacedText } from "./context.ts";

/** 画面に置いてある文章。 */
export interface Texts extends Pick<
  EditorUi,
  "text" | "place" | "lastPosition"
> {
  /** 変わった行・位置・画像を、置いてある文章に当てる */
  take(ch: Changes): void;
}

/** onScroll は、置いてある文章のどれかの位置が動くたびに呼ぶ。 */
export function createTexts(onScroll: () => void): Texts {
  const texts = new Map<string, PlacedText>();
  /** 置いてある文章が増減するたびに変わる数 */
  const [rev, setRev] = createSignal(0);
  const positions = new Map<string, SavedScroll>();
  return {
    text: (key) => (rev(), texts.get(key)),
    place: (key, t) => {
      texts.set(key, t);
      setRev((n) => n + 1);
      const off = t.surface.follow(onScroll);
      return () => {
        off();
        positions.set(key, t.surface.position);
        // 同じ名前の場所を、もう新しい部品が使っていることがある
        if (texts.get(key) === t) texts.delete(key);
        setRev((n) => n + 1);
      };
    },
    lastPosition: (key) => positions.get(key),
    take: (ch) => {
      if (ch.fresh) for (const t of texts.values()) t.surface.renew();
      for (const [key, other] of ch.texts)
        texts.get(key)?.surface.linesChanged(other || ch.fresh);
      for (const [key, to] of ch.scrolls)
        texts
          .get(key)
          ?.surface.scrollTo(to, ch.fresh || ch.texts.get(key) === true);
      if (ch.images.size > 0)
        for (const t of texts.values()) t.surface.imagesChanged();
    },
  };
}
