import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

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
    assert.equal(isTextField(el("input")), true);
    assert.equal(isTextField(el("input[type=search]")), true);
    assert.equal(isTextField(el("textarea")), true);
    assert.equal(isTextField(el("span", "[contenteditable]")), true);
  });

  it("字を打たない input・ほかの要素・打ったものを受けるだけの見えない欄は、数えない", () => {
    assert.equal(isTextField(el("input[type=checkbox]")), false);
    assert.equal(isTextField(el("span", "button")), false);
    assert.equal(isTextField(el("textarea", "[data-keys-only]")), false);
    assert.equal(isTextField(null), false);
  });

  it("ターミナルとエディタの見えない入力欄に、印が付いている", () => {
    const src = (f: string) =>
      readFileSync(new URL(`../../${f}`, import.meta.url), "utf8").replace(
        /\s+/g,
        " ",
      );
    assert.match(
      src("apps/terminal/ui/gui/frontend/ui/TerminalView.tsx"),
      /class="terminal-host"[^>]*data-keys-only/,
    );
    assert.match(
      src("apps/editor/ui/gui/frontend/ui/TypingField.tsx"),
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
      assert.equal(
        fire("pointerdown", at, more),
        false,
        "押したことは止めない",
      );
      between?.();
      return !fire("contextmenu", at, more);
    },
  };
}

describe("右クリックで WebView のメニューを出さない（watchWebMenu）", () => {
  it("字の無い所・字の上では出さず、入力欄では出す", () => {
    const w = fakeWindow();
    assert.equal(w.rightClick(el("li")), false);
    assert.equal(w.rightClick(el("canvas", "[data-keys-only]")), false);
    assert.equal(w.rightClick(el("input")), true);
  });

  it("選んである字の上では、コピーのために出す。選んでいない所では出さない", () => {
    const w = fakeWindow();
    w.select(true);
    assert.equal(w.rightClick(el("p"), 5), true);
    assert.equal(w.rightClick(el("p"), 50), false);
    assert.equal(w.selected(), true);
  });

  it("右クリックで WebKit が選んだ単語は、選んであった字に数えず、選択を戻す", () => {
    const w = fakeWindow();
    const word = () => w.select(true);
    assert.equal(w.rightClick(el("p"), 5, word), false);
    assert.equal(w.selected(), false);
  });
});
