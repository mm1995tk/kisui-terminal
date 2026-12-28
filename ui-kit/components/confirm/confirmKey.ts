// 確かめる問い（消す・閉じる・許すなど）に答えるキー。問いを出す所が行の中でも（ConfirmInline.tsx）、
// Dialog でも（ConfirmCard.tsx）、受けるキーは同じ：y で実行、n と Esc でやめる、Enter では何も起きない。
// 選択肢が 3 つある許可の Dialog だけ、a で「いつも許す」。決まりは docs/design/ui-ux-review.md の「確定と取り消し」。
// 画面の仕組み（Solid）に依らないので、node --test で確かめる。
import { type ComposingKeyLike, isComposingKey } from "../../ime.ts";

/** 判定に使う、キーの形（KeyboardEvent と、テストの見本）。メニューのキー（popupMenuKey.ts）も同じ形で見る */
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
export const TYPING_PAUSE_MS = 500;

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
