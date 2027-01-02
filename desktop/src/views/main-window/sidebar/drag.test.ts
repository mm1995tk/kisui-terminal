import { describe, expect, it } from "vitest";

import {
  dragPosition,
  dropBefore,
  dropTop,
  edgeScroll,
  layoutShifts,
} from "./drag.ts";

const items = [
  { key: "a", mid: 10, span: 20 },
  { key: "b", mid: 30, span: 20 },
  { key: "c", mid: 50, span: 20 },
];

describe("dropBefore", () => {
  // 高さ 20 の行が上端 0・20・40 にある（隣の行の 4 分の 1 は 5px）
  it("上へ動かすとき、行の下端から 4 分の 1 に上端が入ると、その行の前に入る", () => {
    expect(dropBefore(items, "x", 14)).toBe("a");
    expect(dropBefore(items, "x", 15)).toBe("b");
    expect(dropBefore(items, "x", 34)).toBe("b");
    expect(dropBefore(items, "x", 35)).toBe("c");
  });
  it("下へ動かすとき、行の上端から 4 分の 1 に下端が入ると、その行はよける", () => {
    expect(dropBefore(items, "x", 4, true)).toBe("a");
    expect(dropBefore(items, "x", 5, true)).toBe("b");
    expect(dropBefore(items, "x", 24, true)).toBe("b");
    expect(dropBefore(items, "x", 25, true)).toBe("c");
  });
  it("どの行も越えていなければ、一番後ろ（null）", () => {
    expect(dropBefore(items, "x", 80)).toBeNull();
    expect(dropBefore(items, "x", 80, true)).toBeNull();
  });
  it("動かしている行は数えない", () => {
    expect(dropBefore(items, "b", 20)).toBe("c");
    expect(dropBefore(items, "c", 80)).toBeNull();
  });
});

describe("dropTop", () => {
  const slots = [
    { key: "a", top: 0, height: 20 },
    { key: "b", top: 24, height: 20 },
    { key: "c", top: 48, height: 20 },
    { key: "d", top: 72, height: 20 },
  ];
  const at = (self: string, before: string | null) =>
    dropTop(slots, self, before, layoutShifts(slots, self, before));
  it("元の場所に落とすなら、元の上端", () => {
    expect(at("b", "c")).toBe(24);
    expect(at("d", null)).toBe(72);
  });
  it("下へ落とすと、前の行が空けた場所の上端", () => {
    expect(at("a", "c")).toBe(24);
    expect(at("a", null)).toBe(72);
  });
  it("上へ落とすと、その行がいた場所の上端", () => {
    expect(at("d", "b")).toBe(24);
    expect(at("d", "a")).toBe(0);
  });
});

describe("edgeScroll", () => {
  it("端から離れていれば 0", () => {
    expect(edgeScroll(200, 0, 400)).toBe(0);
  });
  it("上の端に寄ると負、下の端に寄ると正で、端に近いほど速い", () => {
    expect(edgeScroll(20, 0, 400) < 0).toBeTruthy();
    expect(edgeScroll(380, 0, 400) > 0).toBeTruthy();
    expect(edgeScroll(0, 0, 400) < edgeScroll(20, 0, 400)).toBeTruthy();
    expect(edgeScroll(400, 0, 400) > edgeScroll(380, 0, 400)).toBeTruthy();
  });
});

describe("layoutShifts", () => {
  // 高さ 20・行間 4 の 4 行
  const slots = [
    { key: "a", top: 0, height: 20 },
    { key: "b", top: 24, height: 20 },
    { key: "c", top: 48, height: 20 },
    { key: "d", top: 72, height: 20 },
  ];
  const obj = (m: Map<string, number>) => Object.fromEntries(m);

  it("元の場所のままなら、だれもよけない", () => {
    expect(obj(layoutShifts(slots, "b", "c"))).toStrictEqual({
      a: 0,
      c: 0,
      d: 0,
    });
  });
  it("下へ動かすと、間にある行が 1 行分（行間も）上へよける", () => {
    expect(obj(layoutShifts(slots, "a", "d"))).toStrictEqual({
      b: -24,
      c: -24,
      d: 0,
    });
    expect(obj(layoutShifts(slots, "a", null))).toStrictEqual({
      b: -24,
      c: -24,
      d: -24,
    });
  });
  it("上へ動かすと、間にある行が 1 行分下へよける", () => {
    expect(obj(layoutShifts(slots, "d", "b"))).toStrictEqual({
      a: 0,
      b: 24,
      c: 24,
    });
    expect(obj(layoutShifts(slots, "c", "a"))).toStrictEqual({
      a: 24,
      b: 24,
      d: 0,
    });
  });
  it("一番後ろの行は、前の行との間を行間として使う", () => {
    expect(obj(layoutShifts(slots, "d", "a"))).toStrictEqual({
      a: 24,
      b: 24,
      c: 24,
    });
  });
  it("動かす行しか無ければ何も返さない", () => {
    expect(layoutShifts([slots[0]!], "a", null).size).toBe(0);
  });
});

describe("dragPosition", () => {
  // 高さ 20・行間 4。a は背が高く（高さ 60）、ヘッダー（真ん中）は上から 10
  const slots = [
    { key: "a", top: 0, height: 60, mid: 10, span: 20 },
    { key: "b", top: 64, height: 20, mid: 74, span: 20 },
    { key: "c", top: 88, height: 20, mid: 98, span: 20 },
  ];
  it("上へは上端、下へは下端を比べる", () => {
    expect(dragPosition(slots, "b", -10, false)).toStrictEqual({
      shift: -10,
      probe: 54,
      down: false,
    });
    expect(dragPosition(slots, "a", 20, false)).toStrictEqual({
      shift: 20,
      probe: 80,
      down: true,
    });
  });
  it("背の高い行は、下端が下の行の 4 分の 1 に入るまで、下の行がよけない", () => {
    const p = dragPosition(slots, "a", 4, false)!;
    expect(dropBefore(slots, "a", p.probe, p.down)).toBe("b");
    const q = dragPosition(slots, "a", 10, false)!;
    expect(dropBefore(slots, "a", q.probe, q.down)).toBe("c");
  });
  it("confine なら、全部の行の上端から下端までの内に収める", () => {
    expect(dragPosition(slots, "b", -500, true)!.shift).toBe(-64);
    expect(dragPosition(slots, "b", 500, true)!.shift).toBe(24);
    expect(dragPosition(slots, "b", 500, false)!.shift).toBe(500);
  });
  it("つかんだ行が無ければ null", () => {
    expect(dragPosition(slots, "x", 0, false)).toBeNull();
  });
});

describe("dragPosition: 一番上へ動かす", () => {
  // 2 行目より下には上の枠（1px）があり、真ん中が行の上端から 11px の所にある
  const tabs = [
    { key: "a", top: 0, height: 20, mid: 10, span: 20 },
    { key: "b", top: 21, height: 20, mid: 32, span: 20 },
  ];
  it("confine で一番上に止めても、一番上の行の前に入れる", () => {
    const p = dragPosition(tabs, "b", -500, true)!;
    expect(p.shift).toBe(-21);
    expect(dropBefore(tabs, "b", p.probe, p.down)).toBe("a");
  });
});
