// 打ちかけの字と IME の窓を出す所。隠れた入力欄（typing.ts）を、打つ相手の上に動かす。
//
// - 本文では、カーソルの位置に出す（moveTo）。
// - 画面の欄（field.tsx の FieldView）では、欄の上に、欄と同じ幅・行の高さ・字で重ねる（cover）。欄は、打ちかけの字の分を空けておく。
//   どの欄でも、確定した後と同じ所に、同じ見た目で出る。

import { widthOf } from "../features/cells.ts";
import type { FieldSpot } from "../features/geometry.ts";
import { evenGap, inCols } from "./cell_size.ts";

export class TypingPlace {
  private readonly el: HTMLTextAreaElement;
  private readonly mac: boolean;
  /** 変換しているか */
  private readonly composing: () => boolean;
  /** 今の場所と見た目 */
  private was = "";
  /** 画面の欄に重ねているか */
  private covering = false;
  /** 出す所が、字を桁にそろえて描くか。本文と、桁で折り返す欄 */
  private grid = true;

  constructor(el: HTMLTextAreaElement, mac: boolean, composing: () => boolean) {
    this.el = el;
    this.mac = mac;
    this.composing = composing;
  }

  /** 打ちかけの字と IME の窓を、本文の (x, y)（画面の左上から。px）に出す。ground は、その行の地の色（無ければ本文の地）。 */
  moveTo(x: number, y: number, ground: string): void {
    // 変換の途中で本文が動いても、打ちかけの字は動かさない
    if (this.composing() && !this.covering) return;
    this.covering = false;
    this.grid = true;
    this.put({
      transform: `translate(${Math.round(x)}px, ${Math.round(y)}px)`,
      "background-color": ground,
    });
    this.fit();
  }

  /**
   * 打ちかけの字と IME の窓を、画面の欄の at に出す。grid は、欄が字を桁にそろえて描くか、look は、欄の字の見た目（CSS）。
   * 変換の途中でも、欄に合わせて動かす。
   */
  cover(
    at: FieldSpot,
    grid: boolean,
    look: Readonly<Record<string, string>>,
  ): void {
    this.covering = true;
    this.grid = grid;
    this.put({
      ...look,
      left: `${at.x}px`,
      top: `${at.y}px`,
      // 折り返す欄では、半角の半分だけ広くする。ならした字の間（evenGap）は、行の途中で桁と少しずれ、欄にちょうど入る字が次の行へ落ちる
      width: grid ? `calc(${at.width}px + ${inCols(0.5)})` : `${at.width}px`,
      height: `${at.height}px`,
      "text-indent": `${at.indent}px`,
      "background-color": "transparent",
      // 打つ所は欄の外にあるので、欄がスクロールして隠した行は、ここで切る
      "clip-path": `inset(${at.above}px 0 0)`,
    });
    this.fit();
    // 欄に入りきらない字を打つと、WebView が中身を動かす。欄と同じ所を見せる
    this.el.scrollTo(0, 0);
  }

  private put(css: Readonly<Record<string, string>>): void {
    const now = Object.entries(css)
      .map(([name, value]) => `${name}: ${value}`)
      .join("; ");
    if (now === this.was) return;
    this.was = now;
    this.el.style.cssText = now;
    this.nudge();
  }

  /**
   * 入力欄が動いたことを、macOS の IME に伝える。WebKit は、選んだ範囲が変わったときにしか場所を伝え直さないので、
   * 字を 1 つ足して範囲を動かし、すぐ元に戻す（コードから変えても input は来ない）。
   */
  private nudge(): void {
    const { el } = this;
    const focused = document.activeElement === el;
    if (!this.mac || !focused || this.composing() || el.value) return;
    el.value = " ";
    el.setSelectionRange(1, 1);
    el.value = "";
    el.setSelectionRange(0, 0);
  }

  /** 字の間を、打ちかけの字に合わせる。本文では、入力欄の幅も合わせる。打ちかけの字が変わるたびに呼ぶ。 */
  fit(): void {
    const { style, value } = this.el;
    style.letterSpacing = this.grid ? evenGap(value) : "normal";
    if (this.covering) return;
    style.width = inCols(Math.max(2, widthOf(value) + 1));
  }
}

if (import.meta.vitest) {
  const { beforeEach, afterEach, describe, expect, it, vi } = import.meta
    .vitest;

  // 字の幅を測る canvas は無い。全角の字は、どれも同じ幅とみなす
  beforeEach(() =>
    vi.stubGlobal("document", {
      createElement: () => ({ getContext: () => null }),
    }),
  );
  afterEach(() => vi.unstubAllGlobals());

  const AT: FieldSpot = {
    x: 570,
    y: 62,
    width: 336,
    height: 20,
    indent: 14,
    above: 0,
  };

  function setup() {
    const style = { cssText: "", letterSpacing: "", width: "" };
    const el = { value: "", style, scrollTo: () => {} };
    let composing = false;
    const place = new TypingPlace(
      el as unknown as HTMLTextAreaElement,
      false,
      () => composing,
    );
    return {
      place,
      style,
      /** 変換して text を出しておく。空なら、変換を終える。 */
      compose: (text: string) => {
        composing = text !== "";
        el.value = text;
        place.fit();
      },
    };
  }

  describe("欄に重ねると", () => {
    it("欄の場所と字の見た目で、地を透かして出す。幅は、打ちかけの字に合わせない", () => {
      const { place, style, compose } = setup();
      place.cover(AT, false, { "line-height": "20px" });
      compose("世界");
      expect(style.cssText).toBe(
        "line-height: 20px; left: 570px; top: 62px; width: 336px; height: 20px; text-indent: 14px; background-color: transparent; clip-path: inset(0px 0 0)",
      );
      expect(style.width).toBe("");
    });

    it("桁で折り返す欄では、欄にちょうど入る字が次の行へ落ちないように、半角の半分だけ広くする", () => {
      const { place, style } = setup();
      place.cover(AT, true, {});
      expect(style.cssText).toContain(
        "; width: calc(336px + calc(0.5 * var(--ed-ch)));",
      );
    });
  });

  it("字の間は、本文と桁で折り返す欄では桁にそろえ、1 行の欄では足さない", () => {
    const { place, style, compose } = setup();
    place.moveTo(0, 0, "");
    compose("世界");
    expect(style.letterSpacing).toContain("--ed-wide-gap");
    place.cover(AT, false, {});
    expect(style.letterSpacing).toBe("normal");
    place.cover(AT, true, {});
    expect(style.letterSpacing).toContain("--ed-wide-gap");
    compose("sekai");
    expect(style.letterSpacing).toBe("normal");
  });

  it("変換の途中で、欄に重ねた字は欄と一緒に動き、本文の字は動かない", () => {
    const { place, style, compose } = setup();
    place.cover(AT, false, {});
    compose("世界");
    place.cover({ ...AT, indent: 7 }, false, {});
    expect(style.cssText).toContain("text-indent: 7px");
    compose("");
    place.moveTo(100.4, 34, "var(--ed-curline)");
    const text =
      "transform: translate(100px, 34px); background-color: var(--ed-curline)";
    expect(style.cssText).toBe(text);
    compose("世界");
    place.moveTo(100, 51, "");
    expect(style.cssText).toBe(text);
  });
}
