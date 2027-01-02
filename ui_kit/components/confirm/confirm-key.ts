// 確かめる問い（消す・閉じる・許すなど）に答えるキー。問いを出す所が行の中でも（confirm.tsx の ConfirmInline）、
// Dialog でも（ConfirmCard）、受けるキーは同じ：y で実行、n と Esc でやめる、Enter では何も起きない。
// 選択肢が 3 つある許可の Dialog だけ、a で「いつも許す」。決まりは docs/design/ui-ux-review.md の「確定と取り消し」。
// 画面の仕組み（Solid）に依らない。
import { type ComposingKeyLike, isComposingKey } from "../../ime.ts";

/** 判定に使う、キーの形（KeyboardEvent と、テストの見本）。メニューのキー（popup_menu-key.ts）も同じ形で見る */
export interface ConfirmKeyLike extends ComposingKeyLike {
  ctrlKey: boolean;
  altKey: boolean;
  metaKey: boolean;
  repeat?: boolean;
}

/** 問いへの答え。always は、選択肢が 3 つある許可の Dialog だけ */
export type ConfirmAnswer = "yes" | "no" | "always";

/**
 * 問いを出している間のキーを、答えにする。答えのキーでなければ null（Enter も null）。
 * 大文字（Shift や Caps Lock）でも同じ。Ctrl・Cmd・Alt を重ねたものと、変換中のキーは受けない。
 * 押しっぱなしの繰り返しは、やめる方だけを受ける（問いを出したキーや、打っていた字の続きで実行しないように）。
 */
export function confirmKey(
  e: ConfirmKeyLike,
  always = false,
): ConfirmAnswer | null {
  if (isComposingKey(e)) return null;
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  switch (e.key) {
    case "n":
    case "N":
    case "Escape":
      return "no";
    case "y":
    case "Y":
      return e.repeat ? null : "yes";
    case "a":
    case "A":
      return always && !e.repeat ? "always" : null;
  }
  return null;
}

/** 行の中で確かめている間のキーを受ける。答えのほかのキーは止める（ほかの操作をしない）。Tab と、修飾キーを重ねたものは通す。 */
export function takeConfirmKey(
  e: ConfirmKeyLike & { preventDefault: () => void },
  on: { yes: () => void; no: () => void },
): void {
  const k = confirmKey(e);
  if (k !== null) {
    e.preventDefault();
    if (k === "yes") on.yes();
    else on.no();
    return;
  }
  if (e.key !== "Tab" && !e.metaKey && !e.ctrlKey && !e.altKey)
    e.preventDefault();
}

/** 押しただけでは字にならないキー（打つ手が動いたとは数えない。大文字の Y を打つ前の Shift など） */
const MODIFIERS: ReadonlySet<string> = new Set([
  "Shift",
  "Control",
  "Alt",
  "Meta",
  "CapsLock",
]);

/** プログラムの頼みで出た Dialog が、実行する答えのキーを受けるまでに、打つ手が止まっている間（ミリ秒）。 */
const TYPING_PAUSE_MS = 500;

/**
 * プログラムの頼みで（人の操作と関係なく）出た Dialog の見張り。ターミナルに打っていた続きの y や a で許さないように、
 * 打つ手が pauseMs 止まるまで、実行する答えのキーを受けない。keyPressed は、Dialog に届いたキーごとに呼び、受けてよいかを返す。
 * now は今の時刻（ミリ秒）。やめる答えは、見張りを通さずにすぐ受ける。
 */
export function createTypingPause(
  now: () => number,
  pauseMs = TYPING_PAUSE_MS,
): { keyPressed: (key: string) => boolean } {
  let last = now();
  return {
    keyPressed(key) {
      if (MODIFIERS.has(key)) return false;
      const at = now();
      const paused = at - last >= pauseMs;
      last = at;
      return paused;
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
}
