import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  START_FOCUS_MAX_FRAMES,
  startTerminalFocus,
  type StartTerminalFocusEnv,
} from "./startTerminalFocus.ts";

/** フレームと入力を手で進める env。 */
function fakeEnv(results: Array<"done" | "retry">) {
  const queue: Array<() => void> = [];
  let input: (() => void) | undefined;
  let tries = 0;
  const env: StartTerminalFocusEnv = {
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

describe("startTerminalFocus", () => {
  it("向けられたら 1 回で終わる", () => {
    const f = fakeEnv(["done"]);
    startTerminalFocus(f.env);
    assert.equal(f.tries(), 1);
    assert.equal(f.pending(), 0);
    assert.equal(f.listening(), false);
  });

  it("ターミナルが開くまで、1 フレームごとに試す", () => {
    const f = fakeEnv(["retry", "retry", "done"]);
    startTerminalFocus(f.env);
    assert.equal(f.tries(), 1);
    f.frame();
    assert.equal(f.tries(), 2);
    f.frame();
    assert.equal(f.tries(), 3);
    assert.equal(f.pending(), 0);
    assert.equal(f.listening(), false);
  });

  it("待っている間に利用者が押したら、あとから向けない", () => {
    const f = fakeEnv(["retry", "done"]);
    startTerminalFocus(f.env);
    f.press();
    f.frame();
    assert.equal(f.tries(), 1);
    assert.equal(f.pending(), 0);
    assert.equal(f.listening(), false);
  });

  it("向けられないまま時間が過ぎたら、やめる", () => {
    const f = fakeEnv(["retry"]);
    startTerminalFocus(f.env);
    for (let i = 0; i < START_FOCUS_MAX_FRAMES + 5; i++) f.frame();
    assert.equal(f.tries(), START_FOCUS_MAX_FRAMES);
    assert.equal(f.listening(), false);
  });

  it("返した関数で取り消せる", () => {
    const f = fakeEnv(["retry"]);
    const stop = startTerminalFocus(f.env);
    stop();
    f.frame();
    assert.equal(f.tries(), 1);
    assert.equal(f.listening(), false);
  });
});
