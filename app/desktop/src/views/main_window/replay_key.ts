// 移っている間に打たれたキー（features/workspaces/typeahead.ts）のうち、取っておくものを選び、あとで打ち直す。
import { isComposingKey } from "#support/ui/ime.ts";
import { isOperationKey } from "../../features/workspaces/last_tab.ts";

/**
 * キー e を取っておいて、あとで打ち直せるか。日本語の変換のキー・dead key・Cmd を押したキー（貼り付けなど）・
 * Ctrl+Shift のキー（Linux の貼り付けなど）は、webview の既定の動きが要るので、打ち直せない。
 * 入力欄（名前の欄など）に打っているキーも取らない。
 */
export function canReplay(e: KeyboardEvent, mac: boolean): boolean {
  if (isComposingKey(e) || e.key === "Dead" || e.metaKey) return false;
  if ((e.ctrlKey && e.shiftKey) || !isOperationKey(e, mac)) return false;
  const at = e.target;
  return at === document.body || (at instanceof Element && keysOnly(at));
}

/** 要素 at が、打ったキーをプログラムに渡すだけの所（ターミナルと、エディタの隠れた入力欄）か。 */
const keysOnly = (at: Element) => !!at.closest("[data-keys-only]");

/** キー e を、今キーの向いているターミナルかエディタに打ち直す。どちらでもなければ何もしない。 */
export function replayKey(e: KeyboardEvent): void {
  const at = document.activeElement;
  if (!at || !keysOnly(at)) return;
  const send = (type: "keydown" | "keypress" | "keyup", code: number) => {
    const ev = new KeyboardEvent(type, {
      key: e.key,
      code: e.code,
      location: e.location,
      ctrlKey: e.ctrlKey,
      shiftKey: e.shiftKey,
      altKey: e.altKey,
      repeat: e.repeat,
      bubbles: true,
      cancelable: true,
      composed: true,
    });
    // KeyboardEvent の引数には無い項目。ターミナルは、これで字を打つキーかを見分ける
    for (const p of ["keyCode", "which", "charCode"] as const)
      Object.defineProperty(ev, p, {
        value: p === "charCode" && type !== "keypress" ? 0 : code,
      });
    return at.dispatchEvent(ev);
  };
  // ターミナルが keydown で送らない字（大文字・空白など）は、webview と同じに、続けて keypress を送る
  if (send("keydown", e.which) && [...e.key].length === 1)
    send("keypress", e.key.codePointAt(0)!);
  // 本物の keyup は、もう前の所に届いていることがある。押したままにならないように、離したことも伝える
  send("keyup", e.which);
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;

  /** 画面の要素の代わり。keysOnly なら、打ったキーをプログラムに渡すだけの所（ターミナル・エディタ）の中にある */
  class FakeElement extends EventTarget {
    readonly keysOnly: boolean;
    constructor(keysOnly: boolean) {
      super();
      this.keysOnly = keysOnly;
    }
    closest(selector: string) {
      return selector === "[data-keys-only]" && this.keysOnly ? this : null;
    }
  }

  class FakeKeyboardEvent extends Event {
    constructor(type: string, init: KeyboardEventInit) {
      super(type, init);
      for (const [name, value] of Object.entries(init))
        if (!(name in this)) Object.assign(this, { [name]: value });
    }
  }

  describe("移っている間に打ったキーの打ち直し", () => {
    const body = new FakeElement(false);
    const page = { body, activeElement: body };
    beforeEach(() => {
      vi.stubGlobal("document", page);
      vi.stubGlobal("Element", FakeElement);
      vi.stubGlobal("KeyboardEvent", FakeKeyboardEvent);
    });
    afterEach(() => void vi.unstubAllGlobals());

    const key = (target: FakeElement, more: object = {}) =>
      ({ key: "o", code: "KeyO", which: 79, target, ...more }) as never;

    /** o を el に打ち直して、届いたキー。takes なら、keydown を受ける（エディタ） */
    const replayed = (el: FakeElement, takes: boolean) => {
      page.activeElement = el;
      const got: Event[] = [];
      for (const type of ["keydown", "keypress", "keyup"])
        el.addEventListener(type, (e) => {
          got.push(e);
          if (takes) e.preventDefault();
        });
      replayKey(key(body));
      return got;
    };

    it("ターミナルとエディタに打ったキーは取っておける。入力欄に打ったキー・変換のキー・Cmd のキーは取らない", () => {
      const terminal = new FakeElement(true);
      expect(canReplay(key(terminal), true)).toBe(true);
      expect(canReplay(key(body), true)).toBe(true);
      expect(canReplay(key(new FakeElement(false)), true)).toBe(false);
      expect(canReplay(key(terminal, { keyCode: 229 }), true)).toBe(false);
      expect(canReplay(key(terminal, { metaKey: true }), true)).toBe(false);
    });

    it("押したことと離したことを 1 回ずつ打ち直す。keydown で受けない字は、keypress でも送る", () => {
      const down = { type: "keydown", key: "o", keyCode: 79 };
      const press = { type: "keypress", key: "o", keyCode: 111 };
      const up = { type: "keyup", key: "o", keyCode: 79 };
      expect(replayed(new FakeElement(true), true)).toMatchObject([down, up]);
      expect(replayed(new FakeElement(true), false)).toMatchObject([
        down,
        press,
        up,
      ]);
    });

    it("今キーがあるのが入力欄なら、打たない", () => {
      expect(replayed(new FakeElement(false), false)).toStrictEqual([]);
    });
  });
}
