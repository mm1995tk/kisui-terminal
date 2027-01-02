import { describe, expect, it } from "vitest";

import { createPageWaiters } from "./pageWaiters.ts";

/** 答えがまだ出ていないか（次の回しで見る）。 */
const pending = async (p: Promise<boolean>): Promise<boolean> => {
  let done = false;
  void p.then(() => (done = true));
  await new Promise((r) => setTimeout(r, 0));
  return !done;
};

describe("ページができるのを待つ（#617）", () => {
  it("ページができたら、待っている人みんなに true を答える", async () => {
    const w = createPageWaiters();
    const a = w.wait("t1", true);
    const b = w.wait("t1", true);
    expect(await pending(a)).toBe(true);
    w.opened("t1");
    expect(await Promise.all([a, b])).toStrictEqual([true, true]);
  });

  it("ページを作れなかったら、false を答える", async () => {
    const w = createPageWaiters();
    const a = w.wait("t1", true);
    w.failed("t1");
    expect(await a).toBe(false);
  });

  it("待つ間にタブが閉じられたら（forget）、false を答える。ほかのタブの待ちは続く", async () => {
    const w = createPageWaiters();
    const a = w.wait("t1", true);
    const b = w.wait("t2", true);
    w.forget(new Set(["t2"]));
    expect(await a).toBe(false);
    expect(await pending(b)).toBe(true);
    w.opened("t2");
    expect(await b).toBe(true);
  });

  it("先にできていたタブには、すぐ true を答える。閉じて忘れたあとは、答えない", async () => {
    const w = createPageWaiters();
    w.opened("t1");
    expect(await w.wait("t1", true)).toBe(true);
    w.forget(new Set());
    expect(await w.wait("t1", false)).toBe(false);
  });

  it("もうタブが無ければ、待たずに false を答える", async () => {
    const w = createPageWaiters();
    expect(await w.wait("t1", false)).toBe(false);
  });
});
