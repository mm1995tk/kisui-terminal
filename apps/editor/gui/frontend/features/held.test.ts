import assert from "node:assert/strict";
import { it } from "node:test";

import { applyParts } from "./held.ts";
import { EditorStore } from "./store.ts";
import type { Line, LinePart } from "../../schema/wire.ts";

/** 決まった並びの乱数。 */
function random(seed: number) {
  let x = seed;
  return (n: number) => {
    x = (x * 1103515245 + 12345) & 0x7fffffff;
    return x % n;
  };
}

it("持っていない行を使い回す部分が来たら、undefined", () => {
  const was = { from: 10, rows: ["a", "b"] };
  assert.deepEqual(applyParts(was, 0, [{ fresh: ["x"] }, { row: 10, n: 2 }]), {
    from: 0,
    rows: ["x", "a", "b"],
  });
  assert.equal(applyParts(was, 0, [{ row: 9, n: 1 }]), undefined);
  assert.equal(applyParts(was, 0, [{ row: 11, n: 2 }]), undefined);
});

it("行を足す・消す・替える・範囲を動かすのを続けても、文章のとおりの行を持つ", () => {
  const rand = random(7);
  const store = new EditorStore();
  store.apply([{ t: "hello", v: 1 }]);
  let next = 0;
  const line = (): Line => ({ no: 0, w: 4, t: [{ s: `l${next++}` }] });
  let doc = Array.from({ length: 300 }, line);
  let held = { from: 0, rows: [] as Line[] };

  for (let step = 0; step < 400; step++) {
    const before = held.rows;
    const from0 = held.from;
    // 文章を変える
    const at = rand(doc.length + 1);
    const drop = rand(4);
    const add = Array.from({ length: rand(4) }, line);
    doc = [...doc.slice(0, at), ...add, ...doc.slice(at + drop)];
    // 持たせる範囲を変える
    const from = rand(Math.max(1, doc.length - 50));
    const to = Math.min(doc.length, from + 40 + rand(100));
    const rows = doc.slice(from, to);
    // 前に持たせた行は使い回し、番号のずれだけを送る
    const parts: LinePart[] = [];
    rows.forEach((l, i) => {
      const old = before.indexOf(l);
      const no = from + i;
      const last = parts.at(-1);
      if (old < 0) {
        const fresh = { ...l, no };
        if (last?.lines) last.lines = [...last.lines, fresh];
        else parts.push({ lines: [fresh] });
        return;
      }
      const row = from0 + old;
      const shift = no - row;
      if (last?.n && last.row! + last.n === row && (last.shift ?? 0) === shift)
        last.n++;
      else parts.push({ row, n: 1, ...(shift ? { shift } : {}) });
    });
    const ch = store.apply([
      {
        t: "lines",
        key: "k",
        id: "f",
        total: doc.length,
        wide: 4,
        from,
        parts,
      },
    ]);
    assert.equal(ch.lost, false);
    held = { from, rows };
    const got = store.text("k")!;
    assert.equal(got.from, from);
    assert.deepEqual(
      got.rows.map((r) => [r.no, r.line.t![0]!.s]),
      rows.map((l, i) => [from + i, l.t![0]!.s]),
      `${step} 回目`,
    );
  }
});
