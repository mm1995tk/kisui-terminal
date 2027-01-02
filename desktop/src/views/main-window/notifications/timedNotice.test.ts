import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { TimedNotice } from "./timedNotice.ts";

describe("TimedNotice", () => {
  beforeEach(() =>
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }),
  );
  afterEach(() => vi.useRealTimers());

  it("出して、時間が経つと自分で消える", () => {
    const log: boolean[] = [];
    const n = new TimedNotice((v) => log.push(v), 10);
    n.show();
    expect(log).toStrictEqual([true]);
    vi.advanceTimersByTime(10);
    expect(log).toStrictEqual([true, false]);
  });

  it("出ている間にもう一度出すと、数え直す", () => {
    const log: boolean[] = [];
    const n = new TimedNotice((v) => log.push(v), 30);
    n.show();
    vi.advanceTimersByTime(20);
    n.show();
    vi.advanceTimersByTime(20);
    expect(log).toStrictEqual([true, true]);
    vi.advanceTimersByTime(10);
    expect(log).toStrictEqual([true, true, false]);
  });
});
