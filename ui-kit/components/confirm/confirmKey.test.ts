import { describe, expect, it } from "vitest";

import { confirmKey, createTypingPause, takeConfirmKey } from "./confirmKey.ts";

const key = (k: string, extra: object = {}) => ({
  key: k,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: false,
  ...extra,
});

describe("確かめる問いに答えるキー", () => {
  it("y で実行し、n と Esc でやめる。大文字でも同じ", () => {
    for (const k of ["y", "Y"]) expect(confirmKey(key(k)), k).toBe("yes");
    for (const k of ["n", "N", "Escape"])
      expect(confirmKey(key(k)), k).toBe("no");
  });

  it("Enter と、ほかのキーは答えにならない", () => {
    for (const k of ["Enter", " ", "x", "d", "j", "a", "Tab"])
      expect(confirmKey(key(k)), k).toBeNull();
  });

  it("Ctrl・Cmd・Alt を重ねたものと、変換中のキーは答えにならない", () => {
    for (const mod of ["ctrlKey", "metaKey", "altKey"])
      expect(confirmKey(key("y", { [mod]: true })), mod).toBeNull();
    expect(confirmKey(key("y", { isComposing: true }))).toBeNull();
    expect(confirmKey(key("n", { keyCode: 229 }))).toBeNull();
    expect(confirmKey(key("Escape", { isComposing: true }))).toBeNull();
  });

  it("押しっぱなしの y では実行しない。押しっぱなしの n ではやめる", () => {
    expect(confirmKey(key("y", { repeat: true }))).toBeNull();
    expect(confirmKey(key("a", { repeat: true }), true)).toBeNull();
    expect(confirmKey(key("n", { repeat: true }))).toBe("no");
  });

  it("a は、いつも許す答えがあるときだけ受ける", () => {
    expect(confirmKey(key("a"), true)).toBe("always");
    expect(confirmKey(key("A"), true)).toBe("always");
    expect(confirmKey(key("a"), false)).toBeNull();
  });
});

describe("行の中で確かめている間のキー", () => {
  /** キー k を渡したときの、答えと、既定の動きを止めたか */
  const take = (k: string, extra: object = {}) => {
    const got: string[] = [];
    let stopped = false;
    takeConfirmKey(
      { ...key(k, extra), preventDefault: () => (stopped = true) },
      { yes: () => got.push("yes"), no: () => got.push("no") },
    );
    return { got, stopped };
  };

  it("y・n・Esc で答え、既定の動きを止める", () => {
    expect(take("y")).toStrictEqual({ got: ["yes"], stopped: true });
    expect(take("n")).toStrictEqual({ got: ["no"], stopped: true });
    expect(take("Escape")).toStrictEqual({ got: ["no"], stopped: true });
  });

  it("Enter やほかの操作のキーは、何もせずに止める", () => {
    for (const k of ["Enter", "j", "x", "?"])
      expect(take(k), k).toStrictEqual({ got: [], stopped: true });
  });

  it("Tab と、修飾キーを重ねたものは通す", () => {
    expect(take("Tab")).toStrictEqual({ got: [], stopped: false });
    expect(take("k", { metaKey: true })).toStrictEqual({
      got: [],
      stopped: false,
    });
  });
});

describe("プログラムの頼みで出た Dialog の、打つ手が止まるまでの見張り", () => {
  it("出てから、打つ手が止まるまでは受けない。打つたびに数え直す", () => {
    let t = 1000;
    const pause = createTypingPause(() => t, 500);
    t += 499;
    expect(pause.keyPressed("l")).toBe(false);
    t += 499;
    expect(pause.keyPressed("y")).toBe(false);
    t += 500;
    expect(pause.keyPressed("y")).toBe(true);
  });

  it("修飾キーだけを押しても、数え直さない（大文字の Y）", () => {
    let t = 1000;
    const pause = createTypingPause(() => t, 500);
    t += 600;
    pause.keyPressed("Shift");
    t += 50;
    expect(pause.keyPressed("Y")).toBe(true);
  });
});
