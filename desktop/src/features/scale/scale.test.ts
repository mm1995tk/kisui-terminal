import { describe, expect, it } from "vitest";

import { loadScale, nextScale, saveScale } from "./scale.ts";

describe("表示の大きさ（#594）", () => {
  it("大きさは選べる値の隣へ動き、端で止まり、0 で戻る", () => {
    expect(nextScale(1, "in")).toBe(1.1);
    expect(nextScale(1, "out")).toBe(0.9);
    expect(nextScale(2, "in")).toBe(2);
    expect(nextScale(0.7, "out")).toBe(0.7);
    expect(nextScale(1.5, "reset")).toBe(1);
  });
  it("覚えた大きさを読み、壊れた値は元に戻す", () => {
    const mem = (v: string | null) => ({
      getItem: () => v,
      setItem: () => {},
    });
    expect(loadScale(mem("1.25"))).toBe(1.25);
    expect(loadScale(mem("9"))).toBe(1);
    expect(loadScale(mem("x"))).toBe(1);
    expect(loadScale(mem(null))).toBe(1);
    expect(loadScale(undefined)).toBe(1);
    let saved = "";
    saveScale({ getItem: () => null, setItem: (_k, v) => (saved = v) }, 1.5);
    expect(saved).toBe("1.5");
  });
});
