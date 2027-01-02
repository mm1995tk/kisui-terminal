// 内蔵ブラウザのページに入れる、キーのスクリプト（pane-apps/browser/native/src/browser_keys.js）。ブラウザの代わりに、必要な部分だけを
// 持つ偽物を渡して動かす。
import { readFileSync } from "node:fs";

import { describe, expect, it } from "vitest";

const src = readFileSync("pane-apps/browser/native/src/browser_keys.js", "utf8")
  .replace("__KISUI_NONCE__", '"n"')
  .replace("__KISUI_KEYS__", "[]");

interface FakeEvent {
  isTrusted: boolean;
  inputType?: string;
  data?: string | null;
}

/** スクリプトを動かす。fire で出来事を起こす（止められたら真を返す）。opened は、開こうとした URL。 */
function load() {
  const listeners = new Map<string, ((e: object) => void)[]>();
  const opened: string[] = [];
  /** 止められた出来事 */
  const prevented = new Set<object>();
  class Event {
    preventDefault() {
      prevented.add(this);
    }
    stopImmediatePropagation() {}
  }
  // スクリプトは、ページに書き換えられる前に、prototype の getter を取り出しておく。getter は、出来事の項目をそのまま返す
  const withGetters = (...names: string[]) => {
    class E extends Event {}
    for (const name of names)
      Object.defineProperty(E.prototype, name, {
        get(this: { fields?: Record<string, unknown> }) {
          return this.fields?.[name];
        },
      });
    return E;
  };
  const win = {
    open: (url: string) => void opened.push(url),
    addEventListener: (name: string, f: (e: object) => void) =>
      void listeners.set(name, [...(listeners.get(name) ?? []), f]),
  };
  const modifiers = ["ctrlKey", "shiftKey", "altKey", "metaKey"];
  new Function("window", "Event", "KeyboardEvent", "InputEvent", src)(
    win,
    Event,
    withGetters("key", "code", ...modifiers, "repeat", "isComposing"),
    withGetters("inputType", "data"),
  );
  return {
    opened,
    fire(
      name: string,
      { isTrusted = true, ...fields }: Partial<FakeEvent> = {},
    ) {
      const e = { isTrusted, fields };
      listeners.get(name)?.forEach((f) => f(e));
      return prevented.has(e);
    },
  };
}

describe("矢印キーの豆腐（#285）：macOS が矢印キーなどに使う私用領域の文字の入力だけを止める", () => {
  it.each([
    // 上下左右（U+F700〜U+F703）と、関数キーの文字の区画（U+F700〜U+F74F）の両端
    ["insertText", "\uF700", true],
    ["insertText", "\uF703", true],
    ["insertText", "\uF74F", true],
    // その外（U+F8FF は Apple のロゴ）
    ["insertText", "\uF6FF", false],
    ["insertText", "\uF750", false],
    ["insertText", "\uF8FF", false],
    // 普通の文字・変換中・貼り付け
    ["insertText", "a", false],
    ["insertText", "あ", false],
    ["insertText", null, false],
    ["insertCompositionText", "\uF700", false],
    ["insertFromPaste", "\uF700", false],
  ])("%s の %j を止めるか：%s", (inputType, data, want) => {
    expect(load().fire("beforeinput", { inputType, data })).toBe(want);
  });

  it("ページのスクリプトが作ったイベントには触らない", () => {
    const e = { inputType: "insertText", data: "\uF700", isTrusted: false };
    expect(load().fire("beforeinput", e)).toBe(false);
  });
});

describe("ページにキーが来た知らせ（#753）", () => {
  const NOTICE = "kisui-key://focus?n=n";

  it("キーが来たときと、そのあとの最初の 1 押しで知らせる。続けて押しても、もう知らせない", () => {
    const { opened, fire } = load();
    fire("focus");
    expect(opened).toStrictEqual([NOTICE]);
    fire("mousedown");
    fire("mousedown");
    expect(opened).toStrictEqual([NOTICE, NOTICE]);
    fire("blur");
    fire("focus");
    expect(opened).toStrictEqual([NOTICE, NOTICE, NOTICE]);
  });

  it("ページのスクリプトが作った出来事では知らせない", () => {
    const { opened, fire } = load();
    fire("focus", { isTrusted: false });
    fire("mousedown", { isTrusted: false });
    fire("mousedown");
    expect(opened).toStrictEqual([]);
  });
});
