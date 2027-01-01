import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { Batcher } from "./batcher.ts";

/** 待っている処理（native 側への頼み・返事）が済むまで待つ。 */
async function settle(): Promise<void> {
  for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
}

describe("Batcher", () => {
  it("送っている間に頼まれた分は溜めて、済んだら次の 1 回でまとめて送る。順は変えない", async () => {
    const batches: number[][] = [];
    let release: (() => void) | undefined;
    const b = new Batcher<number>(async (batch) => {
      batches.push(batch);
      await new Promise<void>((r) => (release = r));
    });
    b.push(1);
    b.push(2);
    b.push(3);
    await settle();
    // 最初の 1 つはすぐ送る。残りは、済むまで送らない（native 側への頼みは 1 つずつ）
    assert.deepEqual(batches, [[1]]);
    release!();
    await settle();
    assert.deepEqual(batches, [[1], [2, 3]]);
    release!();
    await settle();
    b.push(4);
    await settle();
    assert.deepEqual(batches, [[1], [2, 3], [4]]);
  });

  it("送るのに失敗しても止まらず、失敗した分を知らせる", async () => {
    const failed: number[][] = [];
    const sent: number[][] = [];
    const b = new Batcher<number>(
      async (batch) => {
        if (batch.includes(1)) throw new Error("no");
        sent.push(batch);
      },
      (batch) => failed.push(batch),
    );
    b.push(1);
    b.push(2);
    await settle();
    assert.deepEqual(failed, [[1]]);
    assert.deepEqual(sent, [[2]]);
  });
});
