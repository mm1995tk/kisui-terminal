// 名前の行（TitleLine）に並べるものを、押せるものごとにまとめる。コピーの印とファイル名は、1 つのボタンとして押せて、
// マウスを乗せると一緒に光るように、shj は同じ操作を持つ Span を続けて送る。

import type { Span } from "../../schema/wire.ts";

/** 並べるもの 1 つ。 */
export interface TitleItem {
  s: Span;
  /** 入りきらないときに縮めるものか */
  shrinks: boolean;
  /** アイコンの字（Nerd Font）か */
  icon: boolean;
}

/** まとめたもの 1 つ。 */
interface TitlePart {
  /** 押したときの操作。無ければ、押せない */
  do: string | undefined;
  items: TitleItem[];
}

/** アイコンの字 1 つか。Nerd Font のアイコンは、私用領域にある。 */
const isIcon = (s: string) => /^\p{Co}$/u.test(s.trim());

/** spans のうち字のあるものを、同じ操作が続く間ごとにまとめる。shrink は、縮めるものの番号（spans の中で数える）。 */
export function titleParts(
  spans: readonly Span[],
  shrink: number,
): TitlePart[] {
  const parts: TitlePart[] = [];
  spans.forEach((s, i) => {
    if (!s.s.trim()) return;
    const last = parts.at(-1);
    const item = { s, shrinks: i === shrink, icon: isIcon(s.s) };
    if (last && last.do === s.do) last.items.push(item);
    else parts.push({ do: s.do, items: [item] });
  });
  return parts;
}
