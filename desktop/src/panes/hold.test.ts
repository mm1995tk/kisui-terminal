import { describe, expect, it } from "vitest";

import { heldCells, heldFrameOf } from "./hold.ts";

const map = (...xs: string[]) => new Map(xs.map((x) => [x, `at-${x}`]));
const drawnOf =
  (...xs: string[]) =>
  (l: string) =>
    xs.includes(l);

describe("heldCells", () => {
  it("切り替え先のペインがまだ描けていなければ、前のタブのペインを前の位置のまま残す", () => {
    expect(
      heldCells([], map("a1", "a2"), map("b1"), drawnOf("a1", "a2")),
    ).toStrictEqual([
      { link: "a1", view: "at-a1" },
      { link: "a2", view: "at-a2" },
    ]);
  });

  it("切り替え先のペインが全部描けたら、残していたペインを外す", () => {
    const held = [{ link: "a1", view: "at-a1" }];
    expect(
      heldCells(held, map("b1"), map("b1"), drawnOf("a1", "b1")),
    ).toStrictEqual([]);
  });

  it("描けていなかったペインは残さない。続けて切り替えたら、描けていた最初のペインを残し続ける", () => {
    const held = heldCells([], map("a1"), map("b1"), drawnOf("a1"));
    expect(heldCells(held, map("b1"), map("c1"), drawnOf("a1"))).toStrictEqual([
      { link: "a1", view: "at-a1" },
    ]);
  });

  it("途中まで描けた分割のタブを挟んで続けて切り替えても、その描けたペイン（まだ見せていない）は足さない", () => {
    // A（a1）→ B（b1・b2。b1 だけ描けた）→ C
    const held = heldCells([], map("a1"), map("b1", "b2"), drawnOf("a1"));
    expect(
      heldCells(held, map("b1", "b2"), map("c1"), drawnOf("a1", "b1")),
    ).toStrictEqual([{ link: "a1", view: "at-a1" }]);
  });

  it("残していたペインのタブに戻ったら、そのペインは残すのをやめる（そのまま今のペインになる）", () => {
    const held = [{ link: "a1", view: "at-a1" }];
    expect(heldCells(held, map("b1"), map("a1"), drawnOf("a1"))).toStrictEqual(
      [],
    );
    expect(
      heldCells(held, map("b1"), map("a1", "c1"), drawnOf("a1")),
    ).toStrictEqual([]);
  });

  it("同じタブでペインを足した（外れたペインが無い）ときは、何も残さない", () => {
    expect(
      heldCells([], map("a1"), map("a1", "a2"), drawnOf("a1")),
    ).toStrictEqual([]);
  });
});

describe("heldFrameOf", () => {
  it("残し始めたら前のタブのまわりを固め、残している間は使い続け、やめたら今のものに戻す", () => {
    // 残し始めた
    expect(heldFrameOf([], ["a1"], "frame-A", undefined)).toBe("frame-A");
    // 残している間（前のまわりが別のタブのものに変わっても、固めたものを使う）
    expect(heldFrameOf(["a1"], ["a1"], "frame-C", "frame-A")).toBe("frame-A");
    // 残すのをやめた
    expect(heldFrameOf(["a1"], [], "frame-C", "frame-A")).toBeUndefined();
    // 何も残していない
    expect(heldFrameOf([], [], "frame-A", undefined)).toBeUndefined();
  });
});
