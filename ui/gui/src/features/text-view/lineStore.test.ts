import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { AHEAD, BEHIND, CHUNK, LineStore } from "./lineStore.ts";
import type { TextLines, TextPort } from "./port.ts";

const TOTAL = 10_000;

/** 頼まれた範囲を覚え、答える時を選べる口。 */
function fakePort(rev = () => 0) {
  const asked: { from: number; to: number; answer: () => Promise<void> }[] = [];
  const port: TextPort = {
    open: () => Promise.reject(new Error("unused")),
    lines: (from, to) =>
      new Promise<TextLines>((resolve) => {
        const r = rev();
        asked.push({
          from,
          to,
          answer: async () => {
            resolve({
              from,
              rev: r,
              lines: Array.from({ length: to - from }, (_, i) => ({
                t: [["", `${from + i}@${r}`]],
              })),
            });
            await new Promise((done) => setImmediate(done));
          },
        });
      }),
    onChanged: () => () => {},
  };
  /** 頼みが無くなるまで答える。 */
  const answerAll = async () => {
    while (asked.length > 0) await asked.shift()!.answer();
  };
  return { port, asked, answerAll };
}

const store = (port: TextPort, onLoad = (_: readonly number[]) => {}) =>
  new LineStore(port, TOTAL, onLoad, (e) => assert.fail(String(e)));

const has = (s: LineStore, line: number) =>
  s.get(Math.floor(line / CHUNK)) !== undefined;

describe("LineStore", () => {
  it("見えている所を先に頼み、進む先と戻る先まで持つ", async () => {
    const f = fakePort();
    const s = store(f.port);
    s.look(5000, 5050, true);
    assert.equal(f.asked[0]!.from, 5000);
    await f.answerAll();
    for (const line of [5000 - BEHIND, 5000, 5050 + AHEAD])
      assert.ok(has(s, line), `${line} 行目`);
    assert.ok(!has(s, 5050 + AHEAD + 2 * CHUNK));
    assert.equal(s.get(100)![3]!.t[0]![1], "5003@0");
  });

  it("上へ進むときは、上を広く、近い方から頼む", async () => {
    const f = fakePort();
    const s = store(f.port);
    s.look(5000, 5050, false);
    assert.equal(f.asked[1]!.to, 5000);
    await f.answerAll();
    assert.ok(has(s, 5000 - AHEAD));
    assert.ok(!has(s, 5050 + AHEAD));
  });

  it("持っている所を動く間は、何も頼まない", async () => {
    const f = fakePort();
    const s = store(f.port);
    s.look(0, 50, true);
    await f.answerAll();
    s.look(0, 50, true);
    assert.equal(f.asked.length, 0);
  });

  it("離れた所へ飛んだら、返事を待たずに、その所を頼む", async () => {
    const f = fakePort();
    const s = store(f.port);
    s.look(0, 50, true);
    const first = f.asked.length;
    await f.asked.shift()!.answer();
    f.asked.length = 0;
    s.look(9000, 9050, true);
    assert.ok(first > 1);
    // 前の頼みで枠が埋まっていても、1 つ返るたびに今の所から頼む
    s.look(9000, 9050, true);
    assert.ok(f.asked.every((a) => a.from >= 9000 || a.from < 3000));
  });

  it("行が古くなったら、前の行を出したまま頼み直す", async () => {
    let rev = 0;
    const f = fakePort(() => rev);
    const s = store(f.port);
    s.look(0, 50, true);
    const old = f.asked.shift()!;
    rev = 1;
    s.invalidate();
    await old.answer(); // 古くなる前に頼んだ返事が、後から届く
    assert.equal(s.get(0)![0]!.t[0]![1], "0@0");
    await f.answerAll();
    assert.equal(s.get(0)![0]!.t[0]![1], "0@1");
    assert.equal(s.get(20)![0]!.t[0]![1], "1000@1");
  });

  it("ファイルの終わりの、半端なかたまりも持つ", async () => {
    const f = fakePort();
    const s = new LineStore(
      f.port,
      70,
      () => {},
      (e) => assert.fail(String(e)),
    );
    s.look(0, 69, true);
    await f.answerAll();
    assert.equal(s.get(1)!.length, 20);
  });

  it("届かなければ知らせ、次に見たときに頼み直す", async () => {
    let fail = true;
    const f = fakePort();
    const errors: unknown[] = [];
    const s = new LineStore(
      {
        ...f.port,
        lines: (a, b) =>
          fail ? Promise.reject(new Error("closed")) : f.port.lines(a, b),
      },
      TOTAL,
      () => {},
      (e) => errors.push(e),
    );
    s.look(0, 50, true);
    await new Promise((r) => setImmediate(r));
    assert.ok(errors.length > 0);
    fail = false;
    s.look(0, 50, true);
    await f.answerAll();
    assert.ok(has(s, 0));
  });
});
