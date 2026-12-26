import assert from "node:assert/strict";
import { afterEach, beforeEach, describe, it, mock } from "node:test";

import type { ToEditor } from "../features/wire.ts";
import { Typing } from "./typing.ts";

function field() {
  const el = Object.assign(new EventTarget(), {
    value: "",
    dataset: {} as Record<string, string>,
    style: {} as Record<string, string>,
    focus: () => {
      page.activeElement = el;
    },
    /** フォーカスが外れる前に、WebView がすること */
    beforeBlur: () => {},
    blur: () => {
      page.activeElement = null;
      el.beforeBlur();
      el.dispatchEvent(new Event("blur"));
    },
  });
  const page: { activeElement: unknown } = { activeElement: el };
  Object.assign(globalThis, { document: page });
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
    el,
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
    /** 変換して、確定せずに text を出しておく。 */
    begin: (text: string) => {
      on("compositionstart");
      el.value = text;
      on("input");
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

  it("変換している間に画面を押すと、見えている字を送り、すぐ次のキーを受ける", () => {
    const f = field();
    f.begin("日本");
    f.typing.settle();
    assert.deepEqual(f.sent, ["text 日本"]);
    assert.deepEqual(f.composed, ["on", "sent"]);
    assert.ok(f.typing.focused);
    // WebView は、後から変換を終わらせ、字を入れ直す
    f.el.value = "";
    f.on("input");
    f.el.value = "日本";
    f.on("input");
    f.on("compositionend");
    mock.timers.tick(0);
    f.key("j");
    f.convert("日本");
    mock.timers.tick(0);
    assert.deepEqual(f.sent, ["text 日本", "key j", "text 日本"]);
    assert.deepEqual(f.composed, ["on", "sent", "on", "sent"]);
  });

  // 変換が終わった知らせ（compositionend）と、字が入り直すこと（input）と、押した知らせの順は、OS と IME による
  describe("変換している間に画面を押すと、字は押したことの前に 1 度だけ送る", () => {
    type Step = "end" | "input" | "press" | "later";
    const orders: { name: string; steps: Step[]; inBlur?: Step[] }[] = [
      { name: "終わり → 入る → 押す", steps: ["end", "input", "press"] },
      { name: "終わり → 押す → 入る", steps: ["end", "press", "input"] },
      { name: "入る → 終わり → 押す", steps: ["input", "end", "press"] },
      { name: "入る → 押す → 終わり", steps: ["input", "press", "end"] },
      { name: "押す → 終わり → 入る", steps: ["press", "end", "input"] },
      { name: "押す → 入る → 終わり", steps: ["press", "input", "end"] },
      {
        name: "押す → 終わり → 間を置いて入る",
        steps: ["press", "end", "later", "input"],
      },
      {
        name: "押す → 間を置いて終わる",
        steps: ["press", "later", "input", "end"],
      },
      // macOS：フォーカスを外すと、外れた知らせより先に、変換が終わった知らせが来る
      {
        name: "押す（外す間に、終わり → 入る）",
        steps: ["press"],
        inBlur: ["end", "input"],
      },
      {
        name: "押す（外す間に、入る → 終わり）",
        steps: ["press"],
        inBlur: ["input", "end"],
      },
      {
        name: "押す（外す間に終わる）→ 入る",
        steps: ["press", "input"],
        inBlur: ["end"],
      },
    ];
    for (const { name, steps, inBlur = [] } of orders)
      it(name, () => {
        const f = field();
        const did: Record<Step, () => void> = {
          end: () => f.on("compositionend", { data: "日本" }),
          input: () => {
            // 打ちかけの字を消してから、確定した字を入れる
            for (const value of ["", "日本"]) {
              f.el.value = value;
              f.on("input");
            }
          },
          press: () => {
            f.typing.settle();
            f.sent.push("press");
          },
          later: () => mock.timers.tick(0),
        };
        const run = (list: Step[]) => {
          for (const step of list) did[step]();
        };
        f.el.beforeBlur = () => run(inBlur);
        f.begin("日本");
        run(steps);
        mock.timers.tick(0);
        f.key("j");
        assert.deepEqual(f.sent, ["text 日本", "press", "key j"]);
        assert.ok(f.typing.focused);
        assert.ok(!("composing" in f.el.dataset));
        // 同じ字を続けて変換しても、また送る
        f.convert("日本");
        mock.timers.tick(0);
        assert.deepEqual(f.sent.slice(3), ["text 日本"]);
      });
  });

  it("変換をやめたすぐ後に押しても、やめた字は送らない", () => {
    const f = field();
    f.begin("日本");
    f.el.value = "";
    f.on("input");
    f.on("compositionend", { data: "" });
    f.typing.settle();
    mock.timers.tick(0);
    assert.deepEqual(f.sent, []);
    assert.deepEqual(f.composed, ["on", "off"]);
  });

  it("変換の終わりの知らせが来なくても、送った字を 2 度は送らない", () => {
    const f = field();
    f.begin("日本");
    f.typing.settle();
    f.key("j");
    f.key("k");
    assert.deepEqual(f.sent, ["text 日本", "key j", "key k"]);
  });

  it("確定したばかりの字は、画面を押したことより先に送る", () => {
    const f = field();
    f.convert("日本");
    f.typing.settle();
    assert.deepEqual(f.sent, ["text 日本"]);
    mock.timers.tick(0);
    assert.deepEqual(f.sent, ["text 日本"]);
  });

  it("変換している間に、フォーカスがよそへ移ると送り、ほかのアプリに切り替えただけなら続ける", () => {
    const f = field();
    f.begin("日本");
    f.on("blur"); // 窓がフォーカスを失っても、窓の中では入力欄にフォーカスが残る
    assert.deepEqual(f.sent, []);
    f.el.blur();
    assert.deepEqual(f.sent, ["text 日本"]);
    assert.ok(!f.typing.focused);
  });
});
