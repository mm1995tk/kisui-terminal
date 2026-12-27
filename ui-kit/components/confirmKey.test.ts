import assert from "node:assert/strict";
import { describe, it } from "node:test";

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
    for (const k of ["y", "Y"]) assert.equal(confirmKey(key(k)), "yes", k);
    for (const k of ["n", "N", "Escape"])
      assert.equal(confirmKey(key(k)), "no", k);
  });

  it("Enter と、ほかのキーは答えにならない", () => {
    for (const k of ["Enter", " ", "x", "d", "j", "a", "Tab"])
      assert.equal(confirmKey(key(k)), null, k);
  });

  it("Ctrl・Cmd・Alt を重ねたものと、変換中のキーは答えにならない", () => {
    for (const mod of ["ctrlKey", "metaKey", "altKey"])
      assert.equal(confirmKey(key("y", { [mod]: true })), null, mod);
    assert.equal(confirmKey(key("y", { isComposing: true })), null);
    assert.equal(confirmKey(key("n", { keyCode: 229 })), null);
    assert.equal(confirmKey(key("Escape", { isComposing: true })), null);
  });

  it("押しっぱなしの y では実行しない。押しっぱなしの n ではやめる", () => {
    assert.equal(confirmKey(key("y", { repeat: true })), null);
    assert.equal(confirmKey(key("a", { repeat: true }), true), null);
    assert.equal(confirmKey(key("n", { repeat: true })), "no");
  });

  it("a は、いつも許す答えがあるときだけ受ける", () => {
    assert.equal(confirmKey(key("a"), true), "always");
    assert.equal(confirmKey(key("A"), true), "always");
    assert.equal(confirmKey(key("a"), false), null);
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
    assert.deepEqual(take("y"), { got: ["yes"], stopped: true });
    assert.deepEqual(take("n"), { got: ["no"], stopped: true });
    assert.deepEqual(take("Escape"), { got: ["no"], stopped: true });
  });

  it("Enter やほかの操作のキーは、何もせずに止める", () => {
    for (const k of ["Enter", "j", "x", "?"])
      assert.deepEqual(take(k), { got: [], stopped: true }, k);
  });

  it("Tab と、修飾キーを重ねたものは通す", () => {
    assert.deepEqual(take("Tab"), { got: [], stopped: false });
    assert.deepEqual(take("k", { metaKey: true }), { got: [], stopped: false });
  });
});

describe("プログラムの頼みで出た Dialog の、打つ手が止まるまでの見張り", () => {
  it("出てから、打つ手が止まるまでは受けない。打つたびに数え直す", () => {
    let t = 1000;
    const pause = createTypingPause(() => t, 500);
    t += 499;
    assert.equal(pause.keyPressed("l"), false);
    t += 499;
    assert.equal(pause.keyPressed("y"), false);
    t += 500;
    assert.equal(pause.keyPressed("y"), true);
  });

  it("修飾キーだけを押しても、数え直さない（大文字の Y）", () => {
    let t = 1000;
    const pause = createTypingPause(() => t, 500);
    t += 600;
    pause.keyPressed("Shift");
    t += 50;
    assert.equal(pause.keyPressed("Y"), true);
  });
});
