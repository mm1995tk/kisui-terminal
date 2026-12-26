import assert from "node:assert/strict";
import { afterEach, beforeEach, describe, it, mock } from "node:test";

import type { ToEditor } from "../features/wire.ts";
import { Typing } from "./typing.ts";

function field() {
  const el = Object.assign(new EventTarget(), {
    value: "",
    dataset: {} as Record<string, string>,
    style: {} as Record<string, string>,
  });
  const sent: string[] = [];
  const composed: string[] = [];
  const typing = new Typing(
    el as unknown as HTMLTextAreaElement,
    false,
    (m: ToEditor) =>
      sent.push(
        m.t === "key"
          ? `key ${m.press.code}`
          : "text" in m
            ? `${m.t} ${m.text}`
            : m.t,
      ),
    (at) => composed.push(at),
  );
  const on = (type: string, more: object = {}) =>
    el.dispatchEvent(Object.assign(new Event(type), more));
  return {
    sent,
    composed,
    typing,
    on,
    key: (key: string, more: object = {}) =>
      on("keydown", {
        key,
        code: key,
        shiftKey: false,
        ctrlKey: false,
        altKey: false,
        metaKey: false,
        ...more,
      }),
    /** 変換して、text に確定する。 */
    convert: (text: string) => {
      on("compositionstart");
      el.value = text;
      on("input");
      on("compositionend");
    },
  };
}

describe("Typing", () => {
  beforeEach(() => mock.timers.enable({ apis: ["setTimeout"] }));
  afterEach(() => mock.timers.reset());

  it("変換の始まりと、確定した字を送ったか・やめたかを知らせる", () => {
    const f = field();
    f.convert("日本");
    assert.deepEqual(f.composed, ["on"]);
    mock.timers.tick(0);
    assert.deepEqual(f.composed, ["on", "sent"]);
    f.convert("");
    mock.timers.tick(0);
    assert.deepEqual(f.composed.slice(2), ["on", "off"]);
    // 確定してすぐ次の変換を始めたら、切れ目を入れない
    f.convert("日");
    f.on("compositionstart");
    mock.timers.tick(0);
    assert.deepEqual(f.composed.slice(4), ["on", "on"]);
  });

  it("変換で確定した字を送る", () => {
    const f = field();
    f.convert("日本");
    assert.deepEqual(f.sent, []);
    mock.timers.tick(0);
    assert.deepEqual(f.sent, ["text 日本"]);
  });

  it("確定した字は、すぐ後に押したキーより先に送り、2 度は送らない", () => {
    const f = field();
    f.convert("日本");
    f.key("Enter");
    mock.timers.tick(0);
    assert.deepEqual(f.sent, ["text 日本", "key enter"]);
  });

  it("確定した字は、すぐ後に貼ったものより先に送る", () => {
    const f = field();
    f.convert("日本");
    f.typing.paste("a\r\nb");
    f.convert("語");
    f.on("paste", { clipboardData: { getData: () => "c" } });
    mock.timers.tick(0);
    assert.deepEqual(f.sent, ["text 日本", "paste a\nb", "text 語", "paste c"]);
  });

  it("変換を確定する Enter は送らず、字だけを送る", () => {
    const f = field();
    f.convert("日本");
    f.key("Enter", { keyCode: 229 });
    mock.timers.tick(0);
    assert.deepEqual(f.sent, ["text 日本"]);
  });
});
