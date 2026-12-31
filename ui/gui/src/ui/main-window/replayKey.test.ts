import assert from "node:assert/strict";
import { afterEach, beforeEach, describe, it } from "node:test";

import { canReplay, replayKey } from "./replayKey.ts";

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

const NAMES = ["document", "Element", "KeyboardEvent"] as const;

describe("移っている間に打ったキーの打ち直し", () => {
  const was = NAMES.map((n) => [n, globalThis[n]] as const);
  const body = new FakeElement(false);
  const page = { body, activeElement: body };
  beforeEach(() => {
    page.activeElement = body;
    Object.assign(globalThis, {
      document: page,
      Element: FakeElement,
      KeyboardEvent: FakeKeyboardEvent,
    });
  });
  afterEach(() => void Object.assign(globalThis, Object.fromEntries(was)));

  const key = (target: FakeElement, more: object = {}) =>
    ({ key: "o", code: "KeyO", which: 79, target, ...more }) as never;

  /** el に届いたキー。takes なら、keydown を受ける（エディタ） */
  const heard = (el: FakeElement, takes: boolean) => {
    const got: string[] = [];
    for (const type of ["keydown", "keypress", "keyup"])
      el.addEventListener(type, (e) => {
        const k = e as KeyboardEvent;
        got.push(`${type} ${k.key} ${k.keyCode}`);
        if (takes) e.preventDefault();
      });
    return got;
  };

  it("ターミナルとエディタに打ったキーは取っておける。入力欄に打ったキーは取らない", () => {
    assert.equal(canReplay(key(new FakeElement(true)), true), true);
    assert.equal(canReplay(key(body), true), true);
    assert.equal(canReplay(key(new FakeElement(false)), true), false);
  });

  it("変換のキーと Cmd のキーは取らない", () => {
    const at = new FakeElement(true);
    assert.equal(canReplay(key(at, { keyCode: 229 }), true), false);
    assert.equal(canReplay(key(at, { metaKey: true }), true), false);
  });

  it("エディタには、押したことと離したことを 1 回ずつ打ち直す", () => {
    page.activeElement = new FakeElement(true);
    const got = heard(page.activeElement, true);
    replayKey(key(body));
    assert.deepEqual(got, ["keydown o 79", "keyup o 79"]);
  });

  it("keydown で受けない字は、keypress でも送る", () => {
    page.activeElement = new FakeElement(true);
    const got = heard(page.activeElement, false);
    replayKey(key(body));
    assert.deepEqual(got, ["keydown o 79", "keypress o 111", "keyup o 79"]);
  });

  it("今キーがあるのが入力欄なら、打たない", () => {
    page.activeElement = new FakeElement(false);
    const got = heard(page.activeElement, false);
    replayKey(key(body));
    assert.deepEqual(got, []);
  });
});
