import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";

import { isTextField, watchWebMenu, type Pressed } from "./webMenu.ts";

/** 要素の代わり。tags は、自分と祖先（内側から。`input[type=checkbox]` のように書く）。 */
const el = (...tags: string[]): Pressed => ({
  isContentEditable: tags.includes("[contenteditable]"),
  closest: (selector) =>
    selector.split(", ").some((s) => {
      const [name, ...nots] = s.split(":not(");
      return tags.some(
        (t) =>
          (t === name || t.startsWith(`${name}[`)) &&
          !nots.some((n) => t.endsWith(n.slice(0, -1))),
      );
    }) || null,
});

describe("字を打つ入力欄か（isTextField）", () => {
  it("input・textarea・contenteditable", () => {
    expect(isTextField(el("input"))).toBe(true);
    expect(isTextField(el("input[type=search]"))).toBe(true);
    expect(isTextField(el("textarea"))).toBe(true);
    expect(isTextField(el("span", "[contenteditable]"))).toBe(true);
  });

  it("字を打たない input・ほかの要素・打ったものを受けるだけの見えない欄は、数えない", () => {
    expect(isTextField(el("input[type=checkbox]"))).toBe(false);
    expect(isTextField(el("span", "button"))).toBe(false);
    expect(isTextField(el("textarea", "[data-keys-only]"))).toBe(false);
    expect(isTextField(null)).toBe(false);
  });

  it("ターミナルとエディタの見えない入力欄に、印が付いている", () => {
    const src = (f: string) =>
      readFileSync(new URL(`../../${f}`, import.meta.url), "utf8").replace(
        /\s+/g,
        " ",
      );
    expect(src("apps/terminal/ui/views/TerminalView.tsx")).toMatch(
      /class="terminal-host"[^>]*data-keys-only/,
    );
    expect(src("apps/editor/gui/frontend/views/TypingField.tsx")).toMatch(
      /class="ed-typing" data-keys-only/,
    );
  });
});

/** Window の代わり。選択は、画面の (0,0)〜(10,10) にある字 1 つを選ぶか、何も選ばないか。 */
function fakeWindow() {
  const target = new EventTarget();
  let selected = false;
  const win = Object.assign(target, {
    getSelection: () => ({
      isCollapsed: !selected,
      rangeCount: selected ? 1 : 0,
      getRangeAt: () => ({
        getClientRects: () => [{ left: 0, top: 0, right: 10, bottom: 10 }],
      }),
      removeAllRanges: () => void (selected = false),
    }),
  }) as unknown as Window;
  watchWebMenu(win);
  const fire = (type: string, at: Pressed, more: object) => {
    const e = new Event(type, { cancelable: true });
    Object.defineProperty(e, "target", { value: at });
    win.dispatchEvent(Object.assign(e, more));
    return e.defaultPrevented;
  };
  return {
    select: (on: boolean) => void (selected = on),
    selected: () => selected,
    /** (x, x) を右クリックする。WebView のメニューが出るなら true。between は、押したあとメニューが出る前に起こること */
    rightClick(at: Pressed, x = 5, between?: () => void): boolean {
      const more = { button: 2, ctrlKey: false, clientX: x, clientY: x };
      expect(fire("pointerdown", at, more), "押したことは止めない").toBe(false);
      between?.();
      return !fire("contextmenu", at, more);
    },
  };
}

describe("右クリックで WebView のメニューを出さない（watchWebMenu）", () => {
  it("字の無い所・字の上では出さず、入力欄では出す", () => {
    const w = fakeWindow();
    expect(w.rightClick(el("li"))).toBe(false);
    expect(w.rightClick(el("canvas", "[data-keys-only]"))).toBe(false);
    expect(w.rightClick(el("input"))).toBe(true);
  });

  it("選んである字の上では、コピーのために出す。選んでいない所では出さない", () => {
    const w = fakeWindow();
    w.select(true);
    expect(w.rightClick(el("p"), 5)).toBe(true);
    expect(w.rightClick(el("p"), 50)).toBe(false);
    expect(w.selected()).toBe(true);
  });

  it("右クリックで WebKit が選んだ単語は、選んであった字に数えず、選択を戻す", () => {
    const w = fakeWindow();
    const word = () => w.select(true);
    expect(w.rightClick(el("p"), 5, word)).toBe(false);
    expect(w.selected()).toBe(false);
  });
});
