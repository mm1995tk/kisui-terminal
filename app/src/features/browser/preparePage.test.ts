import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { PagePreparer } from "./preparePage.ts";

function setup(timeoutMs = 1000) {
  const asked: string[] = [];
  const p = new PagePreparer({
    ask: (id) => void asked.push(id),
    settled: () => {},
    timeoutMs,
  });
  return { p, asked };
}

describe("開き直す Browser tab のページを作ってもらう（#616）", () => {
  it("出しているタブでも、ページを作り終える前なら、作り終えるまで待つ", async () => {
    const { p, asked } = setup();
    let done: boolean | undefined;
    void p.prepare({ id: "b1" }).then((ok) => (done = ok));
    await Promise.resolve();
    assert.equal(done, undefined);
    assert.deepEqual(asked, ["b1"]);
    p.settle("b1", true);
    await Promise.resolve();
    assert.equal(done, true);
  });

  it("作り終えたページ・殻が作ってあるページは、すぐ true。作れなければ false", async () => {
    const { p, asked } = setup();
    p.settle("b1", true);
    assert.equal(await p.prepare({ id: "b1" }), true);
    assert.equal(await p.prepare({ id: "b2", made: true }), true);
    const failed = p.prepare({ id: "b3" });
    p.settle("b3", false);
    assert.equal(await failed, false);
    assert.deepEqual(asked, ["b3"]);
    // 閉じたタブは忘れる
    p.forget(new Set());
    void p.prepare({ id: "b1" });
    assert.deepEqual(asked, ["b3", "b1"]);
    p.settle("b1", false);
  });

  it("待ちきれなければ false", async () => {
    const { p } = setup(1);
    assert.equal(await p.prepare({ id: "b1" }), false);
  });
});
