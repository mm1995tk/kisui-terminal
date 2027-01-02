// ポップアップの中の並びを、幅に合わせて並べる計算。DOM を使わない。

import { spansWidth } from "./cells.ts";
import type {
  ListView,
  Popup,
  PopupName,
  Slice,
  Span,
  TextView,
  View,
} from "../../schema/wire.ts";
import type { SplitView } from "../../schema/wire.ts";

/** ポップアップの外を押したとき、その押したことを下の画面にも渡すか。渡さないものは、答えるまで画面を触らせない。 */
export function pressesThrough(name: PopupName): boolean {
  switch (name) {
    case "palette":
    case "search":
    case "context":
    case "proposal":
    case "trust":
      return false;
    case "find":
    case "point":
    case "completion":
    case "hover":
    case "signature":
    case "card":
    case "composer":
    case "menu":
    case "keys":
    case "cmdline":
    case "confirm":
      return true;
    default:
      return name satisfies never;
  }
}

/** 状態行の所に置くもの（ほかのものに重ねて出さない）。 */
export function onRow(name: PopupName): boolean {
  return name === "cmdline" || name === "confirm";
}

/** 下の画面を押したら閉じるポップアップ。一番上のものが、押したことを下に渡さないものなら無い（それの外を押したことは、PopupLayer が受ける）。 */
export function popupToDismiss(
  popups: readonly Popup[],
): PopupName | undefined {
  const top = popups.filter((p) => !onRow(p.name) && p.name !== "point").at(-1);
  return top && pressesThrough(top.name) ? top.name : undefined;
}

/** キーの一覧の 1 行の高さと、名前を切らずに並べる 1 列の幅（px）。 */
export const GUIDE_PX = { row: 25, col: 200 } as const;

/**
 * キーの一覧 n 個を並べる列と行の数。広さ width・height（px）に入れる。多ければ 2 列。行が入りきらなければ、名前を切ってでも列を足す
 * （行を出さないと、キーがあることも分からない）。
 */
export function guideGrid(
  n: number,
  width: number,
  height: number,
): { cols: number; rows: number } {
  const seen = Math.max(1, Math.floor(height / GUIDE_PX.row));
  const wide = n > 8 && width >= 2 * GUIDE_PX.col ? 2 : 1;
  const most = Math.max(wide, Math.floor((2 * width) / GUIDE_PX.col));
  const cols = Math.min(most, Math.max(wide, Math.ceil(n / seen)));
  return { cols, rows: Math.ceil(n / cols) };
}

/** 文章が長くて一部だけを出しているとき、どこを出しているか。全部出していれば空。 */
export function moreOf(t: TextView | undefined): string {
  const n = t?.lines?.length ?? 0;
  const [top, total] = [t?.top ?? 0, t?.total ?? 0];
  return !t || total <= n ? "" : `${top + n} / ${total}`;
}

/** 形の並び vs の中の、項目の並び。shj が数える順（item の list）に並べる。 */
export function listsOf(vs: Slice<View> | undefined): ListView[] {
  return (vs ?? []).flatMap((v) => {
    if (v.kind === "list") return [v];
    return v.kind === "split" ? listsOf([v.first, v.second]) : [];
  });
}

/** 検索に合った最初の所が w 桁に入るように、並びの左を外に出す桁。 */
export function leftOf(spans: readonly Span[], w: number): number {
  let at = 0;
  let start = -1;
  let end = 0;
  for (const s of spans) {
    const hit = s.bg === "match";
    if (hit && start < 0) start = at;
    if (!hit && start >= 0) break;
    at += spansWidth([s]);
    if (hit) end = at;
  }
  if (start < 0 || end < w) return 0;
  return Math.max(0, start - Math.floor(w / 3));
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("guideGrid", () => {
    it("少なければ 1 列、多くて幅が足りれば 2 列", () => {
      expect(guideGrid(8, 1000, 800)).toStrictEqual({ cols: 1, rows: 8 });
      expect(guideGrid(9, 1000, 800)).toStrictEqual({ cols: 2, rows: 5 });
      expect(guideGrid(9, 300, 800)).toStrictEqual({ cols: 1, rows: 9 });
    });

    it("行が入りきらなければ、入る所まで列を足す", () => {
      expect(guideGrid(30, 1000, 250)).toStrictEqual({ cols: 3, rows: 10 });
      expect(guideGrid(30, 300, 100)).toStrictEqual({ cols: 3, rows: 10 });
    });
  });

  it("文章の一部だけを出しているときだけ、どこかを言う", () => {
    const text = (top: number, total: number): TextView => ({
      kind: "text",
      id: "",
      top,
      total,
      lines: [
        { no: 0, w: 0 },
        { no: 1, w: 0 },
      ],
    });
    expect(moreOf(text(3, 9))).toBe("5 / 9");
    expect(moreOf(text(0, 2))).toBe("");
    expect(moreOf(undefined)).toBe("");
  });

  it("項目の並びを、分けた中のものも、上から順に数える", () => {
    const list = (total: number): ListView => ({
      kind: "list",
      items: [],
      active: -1,
      top: 0,
      total,
    });
    const split: SplitView = {
      kind: "split",
      border: "search",
      first: list(1),
      second: { kind: "text", id: "" },
      active: 0,
    };
    expect(
      listsOf([list(0), split, list(2)]).map((l) => l.total),
    ).toStrictEqual([0, 1, 2]);
  });

  it("合った所が入らない行は、合った所の少し手前から出す", () => {
    const spans = [
      { s: "x".repeat(50) },
      { s: "hit", bg: "match" },
      { s: "yy" },
    ];
    expect(leftOf(spans, 60)).toBe(0);
    expect(leftOf(spans, 30)).toBe(40);
    expect(leftOf([{ s: "x".repeat(50) }], 30)).toBe(0);
  });

  it("下の画面を押したら、一番上のポップアップを閉じる。押したことを下に渡さないものは除く", () => {
    const dismissed = (...names: PopupName[]) =>
      popupToDismiss(
        names.map((name): Popup => ({
          name,
          at: { kind: "place", place: "top" },
        })),
      );
    expect(dismissed()).toBeUndefined();
    expect(dismissed("hover", "completion")).toBe("completion");
    expect(dismissed("find")).toBe("find");
    // 状態行の所に置くものと、押した所の印は、ポップアップの上にあっても数えない
    expect(dismissed("hover", "cmdline", "point")).toBe("hover");
    expect(dismissed("hover", "trust")).toBeUndefined();
  });
}
