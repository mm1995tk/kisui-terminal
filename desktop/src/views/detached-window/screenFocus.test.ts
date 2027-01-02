import { describe, expect, it } from "vitest";

import { createScreenFocus, focusFirst, PAGE_WAIT_MS } from "./screenFocus.ts";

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
      expect(ms).toBe(PAGE_WAIT_MS);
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
    expect(s.sent()).toBe(0);
    s.focus.pressed();
    s.now.onPage = false;
    s.now.taken = true;
    s.pass();
    expect(s.sent()).toBe(0);
  });

  it("押さずにキーが来たら、少し待ってページに向ける", () => {
    const s = setup();
    s.focus.came();
    s.pass();
    expect(s.sent()).toBe(1);
  });

  it("キーを受けない所を押したら、ページに向ける", () => {
    const s = setup();
    s.focus.came();
    s.focus.pressed();
    s.pass();
    expect(s.sent()).toBe(1);
  });

  it("前に押したことは、次にキーが来たときには数えない", () => {
    const s = setup();
    s.focus.pressed();
    s.now.taken = true;
    s.focus.came();
    s.pass();
    expect(s.sent()).toBe(1);
  });

  it("ページでない Pane には、待たずに向ける", () => {
    const s = setup({ onPage: false });
    s.focus.came();
    expect(s.sent()).toBe(1);
    expect(s.waiting()).toBe(false);
  });

  it("待つ間に画面からキーが離れたら、向けない", () => {
    const s = setup();
    s.focus.came();
    s.focus.left();
    s.pass();
    expect(s.sent()).toBe(0);
  });

  it("リーダーや Dialog の間は、画面に残す", () => {
    const s = setup({ held: true });
    s.focus.came();
    expect(s.waiting()).toBe(false);
    const t = setup();
    t.focus.came();
    t.now.held = true;
    t.pass();
    expect(t.sent()).toBe(0);
  });
});

describe("Detached Window の中身が出た直後に、キーを Pane に向ける", () => {
  /** ready は、ターミナルがキーを受けられるか（フォントを読み終えて開いたか） */
  function first(now: { held?: boolean; onPage?: boolean; ready?: boolean }) {
    let taken = false;
    let sent = 0;
    const go = () =>
      focusFirst({
        held: () => now.held ?? false,
        onPage: () => now.onPage ?? false,
        taken: () => taken,
        focusActive: () => {
          sent++;
          if (now.ready && !now.onPage) taken = true;
          return now.ready ?? false;
        },
      });
    return { now, go, sent: () => sent };
  }

  it("ターミナルがキーを受けられるまで、続けて試す", () => {
    const s = first({ ready: false });
    expect(s.go()).toBe(false);
    s.now.ready = true;
    expect(s.go()).toBe(true);
    // もう受けているので、向け直さない
    expect(s.go()).toBe(true);
    expect(s.sent()).toBe(2);
  });

  it("リーダー・Dialog の間は向けず、終わったら向ける", () => {
    const s = first({ ready: true, held: true });
    expect(s.go()).toBe(false);
    expect(s.sent()).toBe(0);
    s.now.held = false;
    expect(s.go()).toBe(true);
    expect(s.sent()).toBe(1);
  });

  it("ページは、向けられたら終える", () => {
    const s = first({ ready: false, onPage: true });
    expect(s.go()).toBe(false);
    s.now.ready = true;
    expect(s.go()).toBe(true);
  });
});
