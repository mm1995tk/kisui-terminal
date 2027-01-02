import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { ToEditor } from "../../schema/wire.ts";
import { CTRL_HOLD_MS, Typing } from "./typing.ts";

function field(mac = false) {
  const el = Object.assign(new EventTarget(), {
    value: "",
    dataset: {} as Record<string, string>,
    style: { cssText: "" } as Record<string, string>,
    scrollTo: () => {},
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
  const page = {
    activeElement: el as unknown,
    /** 画面で選んでいる字 */
    picked: "",
    getSelection: () => page.picked,
    /** 画面で選んでいる字を写した回数 */
    copies: 0,
    execCommand: () => ++page.copies,
    // 字の幅を測る canvas は無い。全角の字は、どれも同じ幅とみなす
    createElement: () => ({ getContext: () => null }),
  };
  Object.assign(globalThis, { document: page });
  const sent: string[] = [];
  const composed: string[] = [];
  const typing = new Typing(
    el as unknown as HTMLTextAreaElement,
    mac,
    (m: ToEditor) =>
      sent.push(
        m.t === "key"
          ? `key ${m.press.code}`
          : "text" in m
            ? `${m.t} ${m.text}`
            : m.t === "ctrlHeld"
              ? `ctrlHeld ${m.on}`
              : m.t,
      ),
    (at, text) => composed.push(`${at} ${text}`.trimEnd()),
  );
  const on = (type: string, more: object = {}) =>
    el.dispatchEvent(Object.assign(new Event(type), more));
  return {
    el,
    sent,
    composed,
    page,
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
  beforeEach(() =>
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }),
  );
  afterEach(() => vi.useRealTimers());

  it("macOS では、insert モードの操作の Cmd のキーだけを送る", () => {
    const f = field(true);
    const cmd = (key: string, code = key, more = {}) => {
      f.key(key, { code, metaKey: true, ...more });
      return f.sent.splice(0);
    };
    expect(cmd("a", "KeyA")).toStrictEqual(["key a"]);
    expect(cmd("Backspace")).toStrictEqual(["key backspace"]);
    expect(cmd("ArrowLeft", "ArrowLeft", { shiftKey: true })).toStrictEqual([
      "key left",
    ]);
    expect(cmd("v", "KeyV")).toStrictEqual([]);
    expect(cmd("h", "KeyH")).toStrictEqual([]);
    expect(cmd("f", "KeyF", { ctrlKey: true })).toStrictEqual([]);
    expect(cmd("S", "KeyS", { shiftKey: true })).toStrictEqual([]);
    f.page.picked = "説明";
    expect(cmd("c", "KeyC")).toStrictEqual([]);
    expect(f.page.copies, "選んだ字のコピーは画面がする").toBe(1);
    f.page.picked = "";
    expect(cmd("c", "KeyC")).toStrictEqual(["key c"]);
    f.on("blur");
    expect(f.sent, "離したことは送らない").toStrictEqual([]);
  });

  it("Ctrl だけを押したままにすると伝え、離すか、フォーカスを失うと取り消す", () => {
    const f = field();
    const ctrl = () => f.key("Control", { ctrlKey: true });
    const up = () => f.on("keyup", { key: "Control", code: "ControlLeft" });
    ctrl();
    vi.advanceTimersByTime(CTRL_HOLD_MS - 1);
    f.key("f", { ctrlKey: true });
    f.on("keyup", { key: "f", code: "f" });
    vi.advanceTimersByTime(CTRL_HOLD_MS);
    up();
    expect(f.sent.splice(0), "すぐ打てば出さない").toStrictEqual([
      "key f",
      "keyup",
    ]);
    ctrl();
    vi.advanceTimersByTime(CTRL_HOLD_MS);
    f.key("f", { ctrlKey: true });
    f.on("keyup", { key: "f", code: "f" });
    expect(f.sent.splice(0)).toStrictEqual(["ctrlHeld true", "key f", "keyup"]);
    up();
    up();
    expect(f.sent.splice(0)).toStrictEqual(["ctrlHeld false"]);
    ctrl();
    vi.advanceTimersByTime(CTRL_HOLD_MS);
    f.on("blur");
    expect(f.sent).toStrictEqual(["ctrlHeld true", "ctrlHeld false"]);
  });

  it("変換の始まりと、確定した字を送ったか・やめたかを知らせる", () => {
    const f = field();
    f.convert("日本");
    expect(f.composed).toStrictEqual(["on", "on 日本"]);
    vi.advanceTimersByTime(0);
    expect(f.composed.splice(0)).toStrictEqual(["on", "on 日本", "sent 日本"]);
    f.convert("");
    vi.advanceTimersByTime(0);
    expect(f.composed.splice(0)).toStrictEqual(["on", "on", "off"]);
    // 確定してすぐ次の変換を始めたら、切れ目を入れない
    f.convert("日");
    f.on("compositionstart");
    vi.advanceTimersByTime(0);
    expect(f.composed).toStrictEqual(["on", "on 日", "on"]);
  });

  it("欄に重ねると、欄の場所と字の見た目で、地を透かして出す", () => {
    const f = field();
    const at = { x: 570, y: 62, width: 336, height: 20, indent: 14, above: 0 };
    f.typing.cover(at, false, { "line-height": "20px" });
    const wide = f.el.style.width;
    f.begin("世界");
    expect(f.el.style.cssText).toBe(
      "line-height: 20px; left: 570px; top: 62px; width: 336px; height: 20px; text-indent: 14px; background-color: transparent; clip-path: inset(0px 0 0)",
    );
    expect(f.el.style.width, "幅を、打ちかけの字に合わせない").toBe(wide);
  });

  it("字の間は、本文と桁で折り返す欄では桁にそろえ、1 行の欄では足さない", () => {
    const f = field();
    const at = { x: 570, y: 62, width: 336, height: 20, indent: 14, above: 0 };
    const gap = () => f.el.style.letterSpacing;
    f.typing.moveTo(0, 0, "");
    f.begin("世界");
    expect(gap()!).toMatch(/--ed-wide-gap/);
    f.typing.cover(at, false, {});
    expect(gap()).toBe("normal");
    f.typing.cover(at, true, {});
    expect(gap()!).toMatch(/--ed-wide-gap/);
    f.el.value = "sekai";
    f.on("input");
    expect(gap()).toBe("normal");
  });

  it("桁で折り返す欄では、欄にちょうど入る字が次の行へ落ちないように、半角の半分だけ広くする", () => {
    const f = field();
    const at = { x: 570, y: 62, width: 336, height: 20, indent: 14, above: 0 };
    f.typing.cover(at, true, {});
    expect(f.el.style.cssText!).toMatch(
      /; width: calc\(336px \+ calc\(0\.5 \* var\(--ed-ch\)\)\);/,
    );
  });

  it("変換の途中で、欄に重ねた字は欄と一緒に動き、本文の字は動かない", () => {
    const f = field();
    const at = { x: 570, y: 62, width: 336, height: 20, indent: 14, above: 0 };
    f.typing.cover(at, false, {});
    f.begin("世界");
    f.typing.cover({ ...at, indent: 7 }, false, {});
    expect(f.el.style.cssText!).toMatch(/text-indent: 7px/);
    f.typing.settle();
    f.on("compositionend");
    f.el.value = "";
    f.typing.moveTo(100.4, 34, "var(--ed-curline)");
    const text =
      "transform: translate(100px, 34px); background-color: var(--ed-curline)";
    expect(f.el.style.cssText).toBe(text);
    f.begin("世界");
    f.typing.moveTo(100, 51, "");
    expect(f.el.style.cssText).toBe(text);
  });

  it("変換で確定した字を送る", () => {
    const f = field();
    f.convert("日本");
    expect(f.sent).toStrictEqual([]);
    vi.advanceTimersByTime(0);
    expect(f.sent).toStrictEqual(["text 日本"]);
  });

  it("確定した字は、すぐ後に押したキーより先に送り、2 度は送らない", () => {
    const f = field();
    f.convert("日本");
    f.key("Enter");
    vi.advanceTimersByTime(0);
    expect(f.sent).toStrictEqual(["text 日本", "key enter"]);
  });

  it("確定した字は、すぐ後に貼ったものより先に送る", () => {
    const f = field();
    f.convert("日本");
    f.typing.paste("a\r\nb");
    f.convert("語");
    f.on("paste", { clipboardData: { getData: () => "c" } });
    vi.advanceTimersByTime(0);
    expect(f.sent).toStrictEqual([
      "text 日本",
      "paste a\nb",
      "text 語",
      "paste c",
    ]);
  });

  it("変換を確定する Enter は送らず、字だけを送る", () => {
    const f = field();
    f.convert("日本");
    f.key("Enter", { keyCode: 229 });
    vi.advanceTimersByTime(0);
    expect(f.sent).toStrictEqual(["text 日本"]);
  });

  it("変換している間に画面を押すと、見えている字を送り、すぐ次のキーを受ける", () => {
    const f = field();
    f.begin("日本");
    f.typing.settle();
    expect(f.sent).toStrictEqual(["text 日本"]);
    expect(f.composed).toStrictEqual(["on", "on 日本", "sent 日本"]);
    expect(f.typing.focused).toBeTruthy();
    // WebView は、後から変換を終わらせ、字を入れ直す
    f.el.value = "";
    f.on("input");
    f.el.value = "日本";
    f.on("input");
    f.on("compositionend");
    vi.advanceTimersByTime(0);
    f.key("j");
    f.convert("日本");
    vi.advanceTimersByTime(0);
    expect(f.sent).toStrictEqual(["text 日本", "key j", "text 日本"]);
    const once = ["on", "on 日本", "sent 日本"];
    expect(f.composed).toStrictEqual([...once, ...once]);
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
          later: () => vi.advanceTimersByTime(0),
        };
        const run = (list: Step[]) => {
          for (const step of list) did[step]();
        };
        f.el.beforeBlur = () => run(inBlur);
        f.begin("日本");
        run(steps);
        vi.advanceTimersByTime(0);
        f.key("j");
        expect(f.sent).toStrictEqual(["text 日本", "press", "key j"]);
        expect(f.typing.focused).toBeTruthy();
        expect(!("composing" in f.el.dataset)).toBeTruthy();
        // 同じ字を続けて変換しても、また送る
        f.convert("日本");
        vi.advanceTimersByTime(0);
        expect(f.sent.slice(3)).toStrictEqual(["text 日本"]);
      });
  });

  it("変換をやめたすぐ後に押しても、やめた字は送らない", () => {
    const f = field();
    f.begin("日本");
    f.el.value = "";
    f.on("input");
    f.on("compositionend", { data: "" });
    f.typing.settle();
    vi.advanceTimersByTime(0);
    expect(f.sent).toStrictEqual([]);
    expect(f.composed).toStrictEqual(["on", "on 日本", "on", "off"]);
  });

  it("変換の終わりの知らせが来なくても、送った字を 2 度は送らない", () => {
    const f = field();
    f.begin("日本");
    f.typing.settle();
    f.key("j");
    f.key("k");
    expect(f.sent).toStrictEqual(["text 日本", "key j", "key k"]);
  });

  it("確定したばかりの字は、画面を押したことより先に送る", () => {
    const f = field();
    f.convert("日本");
    f.typing.settle();
    expect(f.sent).toStrictEqual(["text 日本"]);
    vi.advanceTimersByTime(0);
    expect(f.sent).toStrictEqual(["text 日本"]);
  });

  it("変換している間に、フォーカスがよそへ移ると送り、ほかのアプリに切り替えただけなら続ける", () => {
    const f = field();
    f.begin("日本");
    f.on("blur"); // 窓がフォーカスを失っても、窓の中では入力欄にフォーカスが残る
    expect(f.sent).toStrictEqual([]);
    f.el.blur();
    expect(f.sent).toStrictEqual(["text 日本"]);
    expect(!f.typing.focused).toBeTruthy();
  });
});
