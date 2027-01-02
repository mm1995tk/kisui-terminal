import { afterEach, beforeEach, describe, expect, it } from "vitest";

import { watchCtrlAltKeys } from "./ctrlAltKeys.ts";

class FakeKeyboardEvent extends Event {
  constructor(type: string, init: KeyboardEventInit) {
    super(type, init);
    for (const [name, value] of Object.entries(init))
      if (!(name in this)) Object.assign(this, { [name]: value });
  }
}

class FakeCompositionEvent extends Event {}

/** 日本語入力がオンの Mac で、入力欄にキーを打つ所。macOS の WKWebView で記録した順番と値で、イベントを届ける */
function page() {
  type On = (e: object) => void;
  const watching = new Map<string, On[]>();
  const win = {
    document: {
      activeElement: undefined as unknown,
      body: { dispatchEvent: (e: Event) => field.dispatchEvent(e) },
    },
    addEventListener: (type: string, on: On) =>
      watching.set(type, [...(watching.get(type) ?? []), on]),
    removeEventListener: (type: string, on: On) =>
      watching.set(
        type,
        (watching.get(type) ?? []).filter((f) => f !== on),
      ),
  };
  /** 見張りを通り抜けて、入力欄に届いたもの */
  const got: string[] = [];
  const deliver = (type: string, e: Record<string, unknown>) => {
    let hidden = false;
    const event = {
      type,
      target: field,
      preventDefault() {},
      stopImmediatePropagation: () => (hidden = true),
      ...e,
    };
    for (const on of watching.get(type) ?? []) if (!hidden) on(event);
    if (!hidden) got.push(e.key ? `${type} ${e.key} ${e.keyCode}` : type);
  };
  const field = {
    value: "",
    isConnected: true,
    selectionStart: 0,
    selectionEnd: 0,
    setSelectionRange() {},
    focus: () => deliver("focus", {}),
    blur: () => {
      deliver("compositionend", {});
      deliver("blur", {});
    },
    dispatchEvent: (e: Event) => {
      if (e.type === "compositionend") {
        deliver(e.type, {});
        return true;
      }
      const { key, keyCode, ctrlKey, altKey } = e as KeyboardEvent;
      deliver(e.type, { key, keyCode, ctrlKey, altKey, isTrusted: false });
      return true;
    },
  };
  win.document.activeElement = field;
  const key = (type: string, name: string, at: number, more: object = {}) =>
    deliver(type, {
      key: name,
      code: `Key${name.toUpperCase()}`,
      keyCode: type === "keydown" ? 229 : name.toUpperCase().charCodeAt(0),
      ctrlKey: false,
      altKey: false,
      timeStamp: at,
      isTrusted: true,
      ...more,
    });
  /** 変換の字が text になる */
  const compose = (text: string, starts: boolean) => {
    if (starts) deliver("compositionstart", {});
    deliver("compositionupdate", { data: text.slice(field.value.length) });
    deliver("beforeinput", {});
    field.value = text;
    deliver("input", {});
  };
  const mods = { ctrlKey: true, altKey: true };
  const hold = () => {
    key("keydown", "Control", 1, { ctrlKey: true });
    key("keydown", "Alt", 2, mods);
    got.length = 0;
  };
  const stop = watchCtrlAltKeys(win as unknown as Window);
  return { win, field, got, key, compose, hold, mods, deliver, stop };
}

const COMPOSED = ["compositionstart", "compositionupdate", "beforeinput"];

describe("日本語入力がオンの間の Ctrl+Alt のキー", () => {
  const was = globalThis.KeyboardEvent;
  beforeEach(
    () =>
      void Object.assign(globalThis, {
        KeyboardEvent: FakeKeyboardEvent,
        CompositionEvent: FakeCompositionEvent,
      }),
  );
  afterEach(() => void Object.assign(globalThis, { KeyboardEvent: was }));

  it("キーが変換を始めても、ふつうのキーだけが届き、入力欄に制御文字を残さない", () => {
    const p = page();
    p.field.value = "ls";
    p.hold();
    p.compose("ls\x0e", true);
    p.key("keydown", "n", 10, p.mods);
    p.key("keyup", "n", 20, p.mods);
    expect(p.got).toStrictEqual(["keydown n 78", "keyup n 78"]);
    expect(p.field.value).toBe("ls");
  });

  it("離したことが先に届いたら、押したことの後に、もう 1 度伝える", () => {
    const p = page();
    p.hold();
    p.key("keyup", "k", 20, p.mods);
    p.compose("\x0b", true);
    p.key("keydown", "k", 10, p.mods);
    expect(p.got).toStrictEqual(["keyup k 75", "keydown k 75", "keyup k 75"]);
  });

  it("先に変換していた途中のキーは、変換のキーのまま届く", () => {
    const p = page();
    p.compose("あ", true);
    p.key("keydown", "a", 5);
    p.hold();
    p.compose("a\x0e", false);
    p.key("keydown", "n", 10, p.mods);
    expect(p.got).toStrictEqual([
      "compositionupdate",
      "beforeinput",
      "input",
      "keydown n 229",
    ]);
    expect(p.field.value).toBe("a\x0e");
  });

  it("キーを離したあとと、ほかのアプリから戻ったあとの変換は、そのまま届く", () => {
    for (const release of ["keyup", "blur"]) {
      const p = page();
      p.hold();
      if (release === "keyup") p.key("keyup", "Alt", 3, { ctrlKey: true });
      else p.deliver("blur", { target: p.win });
      p.got.length = 0;
      p.compose("あ", true);
      p.key("keydown", "a", 10);
      expect(p.got).toStrictEqual([...COMPOSED, "input", "keydown a 229"]);
    }
  });

  it("Ctrl と Alt を押したことが届いていなくても、ふつうのキーだけが届く", () => {
    for (const ends of [false, true]) {
      const p = page();
      p.field.value = "ls";
      p.compose("ls\x0e", true);
      // 行き先がページに移ると、keydown の前に変換が終わる
      if (ends) p.deliver("compositionend", {});
      p.key("keydown", "n", 10, p.mods);
      expect(p.got).toStrictEqual([
        "compositionstart",
        "compositionend",
        "keydown n 78",
      ]);
      expect(p.field.value).toBe("ls");
    }
  });

  it("制御文字でない字の変換を始めたキーも、入力欄を元に戻す", () => {
    const p = page();
    p.compose("1", true);
    p.key("keydown", "1", 10, { ...p.mods, code: "Digit1" });
    expect(p.got.slice(-2)).toStrictEqual(["compositionend", "keydown 1 49"]);
    expect(p.field.value).toBe("");
  });

  it("フォーカスがよそへ移っていたら、取り戻さない", () => {
    const p = page();
    p.hold();
    p.compose("\x0e", true);
    p.win.document.activeElement = {};
    p.field.focus = () => expect.unreachable("フォーカスを取り戻した");
    p.key("keydown", "n", 10, p.mods);
    expect(p.got).toStrictEqual(["keydown n 78"]);
    expect(p.field.value).toBe("");
  });

  it("変換が始まらずに、変換中の形のキーだけが届いたら、ふつうのキーにする", () => {
    const p = page();
    p.key("keydown", "n", 10, { ...p.mods, target: { isConnected: false } });
    expect(p.got).toStrictEqual(["keydown n 78"]);
  });

  it("見張りをやめたら、何もしない", () => {
    const p = page();
    p.hold();
    p.stop();
    p.compose("\x0e", true);
    p.key("keydown", "n", 10, p.mods);
    expect(p.got).toStrictEqual([...COMPOSED, "input", "keydown n 229"]);
  });
});
