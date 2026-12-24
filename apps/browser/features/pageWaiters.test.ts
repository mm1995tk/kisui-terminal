import assert from "node:assert/strict";
import { describe, it } from "node:test";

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
    assert.equal(await pending(a), true);
    w.opened("t1");
    assert.deepEqual(await Promise.all([a, b]), [true, true]);
  });

  it("ページを作れなかったら、false を答える", async () => {
    const w = createPageWaiters();
    const a = w.wait("t1", true);
    w.failed("t1");
    assert.equal(await a, false);
  });

  it("待つ間にタブが閉じられたら（forget）、false を答える。ほかのタブの待ちは続く", async () => {
    const w = createPageWaiters();
    const a = w.wait("t1", true);
    const b = w.wait("t2", true);
    w.forget(new Set(["t2"]));
    assert.equal(await a, false);
    assert.equal(await pending(b), true);
    w.opened("t2");
    assert.equal(await b, true);
  });

  it("先にできていたタブには、すぐ true を答える。閉じて忘れたあとは、答えない", async () => {
    const w = createPageWaiters();
    w.opened("t1");
    assert.equal(await w.wait("t1", true), true);
    w.forget(new Set());
    assert.equal(await w.wait("t1", false), false);
  });

  it("もうタブが無ければ、待たずに false を答える", async () => {
    const w = createPageWaiters();
    assert.equal(await w.wait("t1", false), false);
  });
});
