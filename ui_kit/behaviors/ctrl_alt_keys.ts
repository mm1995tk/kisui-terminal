// macOS の日本語入力がオンの間も、Ctrl+Alt のキーを、オフのときと同じキーとして画面に届ける（#983）。
//
// 日本語入力は、変換していないときの Ctrl+Alt+N でも、制御文字（\x0e）1 つの変換を始める。イベントは
//   compositionstart → compositionupdate → beforeinput → input → keydown（変換中のキーの形）→ keyup
// の順に届き、keydown を preventDefault しても、制御文字と変換が入力欄に残る。Shortcut には当たらず、次に打つ字も
// 制御文字の続きになる。そこで、Ctrl と Alt を押している間に始まった変換は、
//   1. 画面のほかの所に知らせない
//   2. keydown が来たら、変換をやめて、入力欄を始まる前に戻す
//   3. その keydown の代わりに、ふつうのキーの keydown を送る
// Ctrl と Alt を押していると分からないまま、変換が始まることもある。内蔵ブラウザのページにキーがある間に押した Ctrl と Alt は、
// 画面に届かない。続けて速く押すと、キーの行き先がページに移った後に、画面に残りのキーが届く。そこで、始まった変換が
// Ctrl+Alt のキーのものかは、次の keydown でも見分ける。そのとき入力欄がもう変換を受けなければ、変換のイベントは無く、
// 変換中の形の keydown だけが届く。それも、ふつうのキーにして送り直す。
//
// 先に字を打って変換している途中の Ctrl+Alt のキーは、変換のキーのまま（変換が Ctrl+Alt より前に始まっている）。

import { isComposingKey } from "../ime.ts";

/** 変換が始まってから keydown までに届くイベントと、変換をやめるときに届くイベント */
const COMPOSING = [
  "compositionupdate",
  "compositionend",
  "beforeinput",
  "input",
] as const;
const FOCUS = ["blur", "focus", "focusin", "focusout"] as const;

type Field = HTMLInputElement | HTMLTextAreaElement;

/** 始まったばかりで、まだ keydown が来ていない変換。 */
interface Started {
  field: Field;
  /** 始まったことだけを知らせて、終わったことは知らせていないか */
  told: boolean;
  /** 続くイベントを、ほかの所に知らせないか */
  hidden: boolean;
  /** 始まる前の、入力欄の中身とカーソル */
  value: string;
  from: number | null;
  to: number | null;
}

/** 記号のキーの keyCode（code ごと） */
const SIGNS: Readonly<Record<string, number>> = {
  Space: 32,
  Semicolon: 186,
  Equal: 187,
  Comma: 188,
  Minus: 189,
  Period: 190,
  Slash: 191,
  Backquote: 192,
  BracketLeft: 219,
  Backslash: 220,
  BracketRight: 221,
  Quote: 222,
};

/** 日本語入力がオフのときの keyCode。 */
function plainKeyCode(code: string): number {
  const char = /^(?:Key([A-Z])|Digit(\d))$/.exec(code);
  return char ? (char[1] ?? char[2]!).charCodeAt(0) : (SIGNS[code] ?? 0);
}

const isField = (t: EventTarget | null): t is Field =>
  !!t && "value" in t && "setSelectionRange" in t;

/** 制御文字だけか。Ctrl+Alt のキーのほかは、制御文字の変換を始めない。 */
const isControl = (text: string | null | undefined): boolean =>
  !!text && [...text].every((c) => c < " " || c === "\x7f");

/** 見張りを始める。ほかの所がキーを受け始める前に、window に 1 回だけ付ける。返す関数でやめる。 */
export function watchCtrlAltKeys(win: Window): () => void {
  /** Ctrl と Alt の両方を押しているか */
  let held = false;
  let started: Started | undefined;
  /** 変換の途中か */
  let open = false;
  /** 変換をやめるために、フォーカスを外して戻している間か */
  let ending = false;
  /** 最後に離したキー。keyup が keydown より先に届くことがある */
  let lastUp: { code: string; at: number } | undefined;

  const hide = (e: Event) => e.stopImmediatePropagation();

  const onStart = (e: Event) => {
    open = true;
    started = undefined;
    if (!isField(e.target)) return;
    const field = e.target;
    started = {
      field,
      told: !held,
      hidden: held,
      value: field.value,
      from: field.selectionStart,
      to: field.selectionEnd,
    };
    if (held) hide(e);
  };
  const onComposing = (e: Event) => {
    if (e.type === "compositionend") open = false;
    if (ending) return hide(e);
    const s = started;
    if (!s || e.target !== s.field) return;
    if (e.type === "compositionupdate" && isControl((e as InputEvent).data))
      s.hidden = true;
    if (s.hidden) hide(e);
    else if (e.type === "compositionend") s.told = false;
  };
  const onFocus = (e: Event) => {
    if (ending && e.target !== win) hide(e);
  };

  /** 変換をやめて、入力欄を始まる前に戻す。 */
  const undo = (s: Started) => {
    ending = true;
    try {
      // WebKit では、フォーカスを外すと変換が終わる。字は残るので、中身を戻す。
      // フォーカスがもうよそへ移っていれば、変換は終わっている。取り戻さない
      const focused = win.document.activeElement === s.field;
      if (focused) s.field.blur();
      s.field.value = s.value;
      if (focused) {
        s.field.focus({ preventScroll: true });
        if (s.from !== null) s.field.setSelectionRange(s.from, s.to);
      }
    } finally {
      ending = false;
      started = undefined;
      open = false;
    }
    // 始まったことを知らせてあれば、何も打たずに終わったことにする
    if (s.told)
      s.field.dispatchEvent(
        new CompositionEvent("compositionend", { data: "", bubbles: true }),
      );
  };

  const onKeyDown = (e: KeyboardEvent) => {
    held = e.ctrlKey && e.altKey;
    if (!e.isTrusted) return;
    if (["Control", "Alt", "Shift"].includes(e.key)) {
      // 音声入力など、キーを使わずに始まった変換。この後の Ctrl+Alt のキーのものではない
      if (!started?.hidden) started = undefined;
      return;
    }
    const s = started;
    started = undefined;
    if (s && (held || s.hidden)) undo(s);
    else if (!held || open || !isComposingKey(e)) return;
    if (!held) return;
    hide(e);
    e.preventDefault();
    // キーの行き先が、もう画面から外れていることがある
    const at = (e.target as Node).isConnected ? e.target! : win.document.body;
    const send = (type: "keydown" | "keyup") => {
      const key = new KeyboardEvent(type, {
        key: e.key,
        code: e.code,
        location: e.location,
        ctrlKey: true,
        altKey: true,
        shiftKey: e.shiftKey,
        metaKey: e.metaKey,
        repeat: type === "keydown" && e.repeat,
        bubbles: true,
        cancelable: true,
        composed: true,
      });
      // KeyboardEvent の引数には無い項目
      for (const name of ["keyCode", "which"])
        Object.defineProperty(key, name, { value: plainKeyCode(e.code) });
      at.dispatchEvent(key);
    };
    send("keydown");
    // 離したことが先に届いていれば、押したままに見えないように、もう 1 度伝える
    if (lastUp?.code === e.code && lastUp.at >= e.timeStamp) send("keyup");
  };
  const onKeyUp = (e: KeyboardEvent) => {
    held = e.ctrlKey && e.altKey;
    if (e.isTrusted) lastUp = { code: e.code, at: e.timeStamp };
  };
  // ほかのアプリへ移ると、離したことが届かない
  const onLeave = (e: Event) => {
    if (e.target === win) held = false;
  };

  const all: [string, (e: never) => void][] = [
    ["keydown", onKeyDown],
    ["keyup", onKeyUp],
    ["compositionstart", onStart],
    ...COMPOSING.map((t) => [t, onComposing] as [string, typeof onComposing]),
    ...FOCUS.map((t) => [t, onFocus] as [string, typeof onFocus]),
    ["blur", onLeave],
  ];
  for (const [type, on] of all)
    win.addEventListener(type, on as EventListener, true);
  return () => {
    for (const [type, on] of all)
      win.removeEventListener(type, on as EventListener, true);
  };
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;

  class FakeKeyboardEvent extends Event {
    constructor(type: string, init: KeyboardEventInit) {
      super(type, init);
      for (const [name, value] of Object.entries(init))
        if (!(name in this)) Object.assign(this, { [name]: value });
    }
  }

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
    const got: (string | object)[] = [];
    const deliver = (type: string, e: object) => {
      let hidden = false;
      const event = {
        type,
        target: field,
        preventDefault() {},
        stopImmediatePropagation: () => (hidden = true),
        ...e,
      };
      for (const on of watching.get(type) ?? []) if (!hidden) on(event);
      if (!hidden) got.push("key" in e ? e : type);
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
        deliver(e.type, e);
        return true;
      },
    };
    win.document.activeElement = field;
    const key = (type: string, name: string, at: number, more: object = {}) =>
      deliver(type, {
        type,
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

  const key = (type: string, name: string, keyCode: number) => ({
    type,
    key: name,
    keyCode,
  });
  const COMPOSED = ["compositionstart", "compositionupdate", "beforeinput"];

  describe("日本語入力がオンの間の Ctrl+Alt のキー", () => {
    beforeEach(() => {
      vi.stubGlobal("KeyboardEvent", FakeKeyboardEvent);
      vi.stubGlobal("CompositionEvent", class extends Event {});
    });
    afterEach(() => void vi.unstubAllGlobals());

    it("キーが変換を始めても、ふつうのキーだけが届き、入力欄に制御文字を残さない", () => {
      const p = page();
      p.field.value = "ls";
      p.hold();
      p.compose("ls\x0e", true);
      p.key("keydown", "n", 10, p.mods);
      p.key("keyup", "n", 20, p.mods);
      expect(p.got).toMatchObject([
        key("keydown", "n", 78),
        key("keyup", "n", 78),
      ]);
      expect(p.field.value).toBe("ls");
    });

    it("離したことが先に届いたら、押したことの後に、もう 1 度伝える", () => {
      const p = page();
      p.hold();
      p.key("keyup", "k", 20, p.mods);
      p.compose("\x0b", true);
      p.key("keydown", "k", 10, p.mods);
      expect(p.got).toMatchObject([
        key("keyup", "k", 75),
        key("keydown", "k", 75),
        key("keyup", "k", 75),
      ]);
    });

    it("先に変換していた途中のキーは、変換のキーのまま届く", () => {
      const p = page();
      p.compose("あ", true);
      p.key("keydown", "a", 5);
      p.hold();
      p.compose("a\x0e", false);
      p.key("keydown", "n", 10, p.mods);
      expect(p.got).toMatchObject([
        "compositionupdate",
        "beforeinput",
        "input",
        key("keydown", "n", 229),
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
        expect(p.got).toMatchObject([
          ...COMPOSED,
          "input",
          key("keydown", "a", 229),
        ]);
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
        expect(p.got).toMatchObject([
          "compositionstart",
          "compositionend",
          key("keydown", "n", 78),
        ]);
        expect(p.field.value).toBe("ls");
      }
    });

    it("制御文字でない字の変換を始めたキーも、入力欄を元に戻す", () => {
      const p = page();
      p.compose("1", true);
      p.key("keydown", "1", 10, { ...p.mods, code: "Digit1" });
      expect(p.got.slice(-2)).toMatchObject([
        "compositionend",
        key("keydown", "1", 49),
      ]);
      expect(p.field.value).toBe("");
    });

    it("フォーカスがよそへ移っていたら、取り戻さない", () => {
      const p = page();
      p.hold();
      p.compose("\x0e", true);
      p.win.document.activeElement = {};
      p.field.focus = () => expect.unreachable("フォーカスを取り戻した");
      p.key("keydown", "n", 10, p.mods);
      expect(p.got).toMatchObject([key("keydown", "n", 78)]);
      expect(p.field.value).toBe("");
    });

    it("変換が始まらずに、変換中の形のキーだけが届いたら、ふつうのキーにする", () => {
      const p = page();
      p.key("keydown", "n", 10, { ...p.mods, target: { isConnected: false } });
      expect(p.got).toMatchObject([key("keydown", "n", 78)]);
    });

    it("見張りをやめたら、何もしない", () => {
      const p = page();
      p.hold();
      p.stop();
      p.compose("\x0e", true);
      p.key("keydown", "n", 10, p.mods);
      expect(p.got).toMatchObject([
        ...COMPOSED,
        "input",
        key("keydown", "n", 229),
      ]);
    });
  });
}
