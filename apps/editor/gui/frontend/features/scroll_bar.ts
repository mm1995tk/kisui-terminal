// 文章に重ねるスクロールバーの、つまみと印の場所の計算。DOM を使わない。

import type { MarkKind, Stripe } from "../../schema/wire.ts";

/** スクロールバーの印 1 つ（px）。 */
interface BarMark {
  top: number;
  height: number;
  kind: MarkKind;
}

/**
 * 変更のある範囲 stripes を、高さ height px のスクロールバーの印にする。total は全部の行の数。step px の目盛りごとに種類を決め
 * （2 つの種類が重なる所は modified）、続いた目盛りはまとめる。行が少なければ、行の高さ rowPx のとおりに置く。
 */
export function barMarks(
  stripes: readonly Stripe[],
  total: number,
  height: number,
  rowPx: number,
  step = 2,
): BarMark[] {
  const cells = Math.floor(height / step);
  if (cells <= 0 || total <= 0) return [];
  const perRow = Math.min(rowPx / step, cells / total);
  const kinds = new Map<number, MarkKind>();
  for (const s of stripes) {
    const from = Math.floor(s.from * perRow);
    const to = Math.max(from + 1, Math.ceil(s.to * perRow));
    for (let i = from; i < Math.min(to, cells); i++) {
      const was = kinds.get(i);
      kinds.set(i, was === undefined || was === s.kind ? s.kind : "modified");
    }
  }
  const out: BarMark[] = [];
  for (const [i, kind] of [...kinds].sort((a, b) => a[0] - b[0])) {
    const last = out.at(-1);
    if (last?.kind === kind && last.top + last.height === i * step)
      last.height += step;
    else out.push({ top: i * step, height: step, kind });
  }
  return out;
}

/** スクロールバーのつまみの場所（px）。全部見えていれば undefined。 */
export function thumb(
  pos: number,
  seen: number,
  all: number,
  track: number,
  least = 24,
): { at: number; size: number } | undefined {
  if (all <= seen + 0.5 || track <= 0) return undefined;
  const size = Math.min(track, Math.max(least, (seen / all) * track));
  const at =
    (Math.max(0, Math.min(pos, all - seen)) / (all - seen)) * (track - size);
  return { at, size };
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  it("行が少なければ、行の高さのとおり。続いた印はまとめる", () => {
    expect(
      barMarks([{ from: 1, to: 3, kind: "added" }], 10, 700, 14),
    ).toStrictEqual([{ top: 14, height: 28, kind: "added" }]);
  });

  it("1 目盛りに 2 つの種類があれば modified。小さい変更も 1 目盛りは出す", () => {
    expect(
      barMarks(
        [
          { from: 0, to: 1, kind: "added" },
          { from: 2, to: 3, kind: "deleted" },
          { from: 99_999, to: 100_000, kind: "added" },
        ],
        100_000,
        100,
        14,
      ),
    ).toStrictEqual([
      { top: 0, height: 2, kind: "modified" },
      { top: 98, height: 2, kind: "added" },
    ]);
  });

  it("つまみは、端まで動き、小さくなりすぎない。全部見えていれば無い", () => {
    expect(thumb(0, 100, 1000, 200)).toStrictEqual({ at: 0, size: 24 });
    expect(thumb(900, 100, 1000, 200)).toStrictEqual({ at: 176, size: 24 });
    expect(thumb(0, 100, 100, 200)).toBeUndefined();
  });
}
