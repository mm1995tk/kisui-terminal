import { batch, createSignal, type Accessor } from "solid-js";

import type { Changes, Shapes } from "../features/store.ts";

/** 届いた形を、描く部品が読む値にする。 */
export type ShownShapes = {
  readonly [K in keyof Shapes]: Accessor<Shapes[K]>;
} & {
  /** 画像が届くたびに変わる数 */
  imagesRev: Accessor<number>;
  /** 木 key の項目が変わるたびに変わる数 */
  nodesRev(key: string): number;
  /** 変わったものを当てる */
  take(ch: Changes): void;
};

/** まだ何も届いていない状態から始める。take で当てた形だけが変わる。Solid の片付けは要らない。 */
export function createShapes(): ShownShapes {
  const [colors, setColors] = createSignal<Shapes["colors"]>({});
  const [head, setHead] = createSignal<Shapes["head"]>([]);
  const [foot, setFoot] = createSignal<Shapes["foot"]>({ bars: [] });
  const [side, setSide] = createSignal<Shapes["side"]>(null);
  const [main, setMain] = createSignal<Shapes["main"]>(null);
  const [popups, setPopups] = createSignal<Shapes["popups"]>([]);
  const [imagesRev, setImagesRev] = createSignal(0);
  const nodesRevs = new Map<string, ReturnType<typeof createSignal<number>>>();
  const nodesRevOf = (key: string) => {
    let s = nodesRevs.get(key);
    if (!s) nodesRevs.set(key, (s = createSignal(0)));
    return s;
  };
  const take = ({ shapes: s, trees, images }: Changes) =>
    batch(() => {
      if (s.colors) setColors(s.colors);
      if (s.head) setHead(s.head);
      if (s.foot) setFoot(s.foot);
      if (s.side !== undefined) setSide(s.side);
      if (s.main !== undefined) setMain(s.main);
      if (s.popups) setPopups(s.popups);
      for (const key of trees) nodesRevOf(key)[1]((n) => (n ?? 0) + 1);
      if (images.size > 0) setImagesRev((n) => n + 1);
    });
  return {
    colors,
    head,
    foot,
    side,
    main,
    popups,
    imagesRev,
    nodesRev: (key) => nodesRevOf(key)[0]()!,
    take,
  };
}
