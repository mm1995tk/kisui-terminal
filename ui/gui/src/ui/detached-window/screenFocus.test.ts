import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { createScreenFocus, PAGE_WAIT_MS } from "./screenFocus.ts";

function setup(over: { onPage?: boolean; held?: boolean } = {}) {
  const now = {
    onPage: over.onPage ?? true,
    held: over.held ?? false,
    taken: false,
  };
  let timer: (() => void) | undefined;
  let sent = 0;
  const focus = createScreenFocus({
    later: (cb, ms) => {
      assert.equal(ms, PAGE_WAIT_MS);
      timer = cb;
      return () => (timer = undefined);
    },
    held: () => now.held,
    onPage: () => now.onPage,
    taken: () => now.taken,
    focusActive: () => sent++,
  });
  return {
    now,
    focus,
    sent: () => sent,
    waiting: () => timer !== undefined,
    pass() {
      const cb = timer;
      timer = undefined;
      cb?.();
    },
  };
}

describe("Detached Window の画面にキーが来たとき、向けている Pane に向け直す", () => {
  it("ページにキーがあるときにターミナルを押したら、キーをページに戻さない", () => {
    const s = setup();
    // 押したことより先に、画面にキーが来る
    s.focus.came();
    assert.equal(s.sent(), 0);
    s.focus.pressed();
    s.now.onPage = false;
    s.now.taken = true;
    s.pass();
    assert.equal(s.sent(), 0);
  });

  it("押さずにキーが来たら、少し待ってページに向ける", () => {
    const s = setup();
    s.focus.came();
    s.pass();
    assert.equal(s.sent(), 1);
  });

  it("キーを受けない所を押したら、ページに向ける", () => {
    const s = setup();
    s.focus.came();
    s.focus.pressed();
    s.pass();
    assert.equal(s.sent(), 1);
  });

  it("前に押したことは、次にキーが来たときには数えない", () => {
    const s = setup();
    s.focus.pressed();
    s.now.taken = true;
    s.focus.came();
    s.pass();
    assert.equal(s.sent(), 1);
  });

  it("ページでない Pane には、待たずに向ける", () => {
    const s = setup({ onPage: false });
    s.focus.came();
    assert.equal(s.sent(), 1);
    assert.equal(s.waiting(), false);
  });

  it("待つ間に画面からキーが離れたら、向けない", () => {
    const s = setup();
    s.focus.came();
    s.focus.left();
    s.pass();
    assert.equal(s.sent(), 0);
  });

  it("リーダーや Dialog の間は、画面に残す", () => {
    const s = setup({ held: true });
    s.focus.came();
    assert.equal(s.waiting(), false);
    const t = setup();
    t.focus.came();
    t.now.held = true;
    t.pass();
    assert.equal(t.sent(), 0);
  });
});
