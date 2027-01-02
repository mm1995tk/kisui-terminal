import { describe, expect, it } from "vitest";

import { focusLastNotified, rememberNotified } from "./lastNotified.ts";

describe("最後に通知を出したペイン", () => {
  it("覚えていなければ何もしない", () => {
    expect(focusLastNotified()).toBe(false);
  });

  it("最後に通知を出したペインを前に出す", () => {
    const calls: string[] = [];
    const forgetA = rememberNotified(() => calls.push("a"));
    const forgetB = rememberNotified(() => calls.push("b"));
    expect(focusLastNotified()).toBe(true);
    expect(calls).toStrictEqual(["b"]);
    // 古いペインが無くなっても、最後のペインは忘れない
    forgetA();
    expect(focusLastNotified()).toBe(true);
    // 最後のペインが無くなれば忘れる
    forgetB();
    expect(focusLastNotified()).toBe(false);
  });
});
