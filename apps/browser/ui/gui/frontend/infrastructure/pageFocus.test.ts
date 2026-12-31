// 内蔵ブラウザのページに入れるスクリプト（apps/browser/ui/gui/shell/src/browser_keys.js）が、ページにキーが来たことを、キーが来たときと、
// そのあとの最初の 1 押しでだけ知らせることを確かめる（#753）。ブラウザの代わりに、必要な部分だけを持つ偽物を渡して動かす。
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

const src = readFileSync(
  new URL("../../shell/src/browser_keys.js", import.meta.url),
  "utf8",
)
  .replace("__KISUI_NONCE__", '"n"')
  .replace("__KISUI_KEYS__", "[]");

/** スクリプトを動かす。fire で出来事を起こし、開こうとした URL を opened に覚える。 */
function load() {
  const listeners = new Map<string, ((e: { isTrusted: boolean }) => void)[]>();
  const opened: string[] = [];
  class Ev {
    preventDefault() {}
    stopImmediatePropagation() {}
  }
  const props = (names: string[]) =>
    Object.fromEntries(names.map((n) => [n, { get: () => "" }]));
  class Key extends Ev {}
  Object.defineProperties(
    Key.prototype,
    props([
      "key",
      "code",
      "ctrlKey",
      "shiftKey",
      "altKey",
      "metaKey",
      "repeat",
      "isComposing",
    ]),
  );
  class Input extends Ev {}
  Object.defineProperties(Input.prototype, props(["inputType", "data"]));
  const win = {
    open: (url: string) => void opened.push(url),
    addEventListener(name: string, f: (e: { isTrusted: boolean }) => void) {
      listeners.set(name, [...(listeners.get(name) ?? []), f]);
    },
  };
  new Function("window", "Event", "KeyboardEvent", "InputEvent", src)(
    win,
    Ev,
    Key,
    Input,
  );
  return {
    opened,
    fire: (name: string, isTrusted = true) =>
      listeners.get(name)?.forEach((f) => f({ isTrusted })),
  };
}

describe("ページにキーが来た知らせ（#753）", () => {
  const NOTICE = "kisui-key://focus?n=n";

  it("キーが来たときと、そのあとの最初の 1 押しで知らせる。続けて押しても、もう知らせない", () => {
    const { opened, fire } = load();
    fire("focus");
    assert.deepEqual(opened, [NOTICE]);
    fire("mousedown");
    fire("mousedown");
    assert.deepEqual(opened, [NOTICE, NOTICE]);
    fire("blur");
    fire("focus");
    assert.equal(opened.length, 3);
  });

  it("ページのスクリプトが作った出来事では知らせない", () => {
    const { opened, fire } = load();
    fire("focus", false);
    fire("mousedown", false);
    fire("mousedown");
    assert.deepEqual(opened, []);
  });
});
