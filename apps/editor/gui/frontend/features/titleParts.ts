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

if (import.meta.vitest) {
  const { expect, test } = import.meta.vitest;

  const icon = { s: " \u{F0137}", do: "copy-path" };
  const name = { s: " a.go ", do: "copy-path" };
  const added = { s: " +1" };
  const split = { s: " [split]", do: "diff-split" };

  test("コピーの印とファイル名は、1 つの押せるものにまとまる", () => {
    expect(titleParts([icon, name, added], 1)).toStrictEqual([
      {
        do: "copy-path",
        items: [
          { s: icon, shrinks: false, icon: true },
          { s: name, shrinks: true, icon: false },
        ],
      },
      { do: undefined, items: [{ s: added, shrinks: false, icon: false }] },
    ]);
  });

  test("操作が違えば、隣り合っていても分ける", () => {
    expect(titleParts([name, split], -1).map((p) => p.do)).toStrictEqual([
      "copy-path",
      "diff-split",
    ]);
  });

  test("字の無いものは並べず、縮めるものの番号もずれない", () => {
    const parts = titleParts([{ s: "  " }, name], 1);
    expect(parts.length).toBe(1);
    expect(parts[0]!.items[0]!.shrinks).toBe(true);
  });

  test("アイコンの代わりの語（file-icons = false）は、アイコンとして扱わない", () => {
    const parts = titleParts([{ s: " copy ", do: "copy-path" }, name], 1);
    expect(parts[0]!.items.map((i) => i.icon)).toStrictEqual([false, false]);
  });
}
