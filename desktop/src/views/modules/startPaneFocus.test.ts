import { describe, expect, it } from "vitest";

import {
  START_FOCUS_MAX_FRAMES,
  startPaneFocus,
  type StartPaneFocusEnv,
} from "./startPaneFocus.ts";

/** フレームと入力を手で進める env。 */
function fakeEnv(results: Array<"done" | "retry">) {
  const queue: Array<() => void> = [];
  let input: (() => void) | undefined;
  let tries = 0;
  const env: StartPaneFocusEnv = {
    nextFrame(cb) {
      queue.push(cb);
      return () => {
        const i = queue.indexOf(cb);
        if (i >= 0) queue.splice(i, 1);
      };
    },
    onUserInput(cb) {
      input = cb;
      return () => {
        input = undefined;
      };
    },
    tryFocus: () => results[Math.min(tries++, results.length - 1)]!,
  };
  return {
    env,
    frame: () => queue.shift()?.(),
    pending: () => queue.length,
    press: () => input?.(),
    listening: () => input !== undefined,
    tries: () => tries,
  };
}

describe("startPaneFocus", () => {
  it("向けられたら 1 回で終わる", () => {
    const f = fakeEnv(["done"]);
    startPaneFocus(f.env);
    expect(f.tries()).toBe(1);
    expect(f.pending()).toBe(0);
    expect(f.listening()).toBe(false);
  });

  it("ターミナルが開くまで、1 フレームごとに試す", () => {
    const f = fakeEnv(["retry", "retry", "done"]);
    startPaneFocus(f.env);
    expect(f.tries()).toBe(1);
    f.frame();
    expect(f.tries()).toBe(2);
    f.frame();
    expect(f.tries()).toBe(3);
    expect(f.pending()).toBe(0);
    expect(f.listening()).toBe(false);
  });

  it("待っている間に利用者が押したら、あとから向けない", () => {
    const f = fakeEnv(["retry", "done"]);
    startPaneFocus(f.env);
    f.press();
    f.frame();
    expect(f.tries()).toBe(1);
    expect(f.pending()).toBe(0);
    expect(f.listening()).toBe(false);
  });

  it("向けられないまま時間が過ぎたら、やめる", () => {
    const f = fakeEnv(["retry"]);
    startPaneFocus(f.env);
    for (let i = 0; i < START_FOCUS_MAX_FRAMES + 5; i++) f.frame();
    expect(f.tries()).toBe(START_FOCUS_MAX_FRAMES);
    expect(f.listening()).toBe(false);
  });

  it("返した関数で取り消せる", () => {
    const f = fakeEnv(["retry"]);
    const stop = startPaneFocus(f.env);
    stop();
    f.frame();
    expect(f.tries()).toBe(1);
    expect(f.listening()).toBe(false);
  });
});
