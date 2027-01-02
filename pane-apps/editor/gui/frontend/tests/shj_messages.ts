// shj から届くメッセージを続けて当てて、shj と同じ文章を持つ。
import { readdirSync, readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

import type { Line, LinePart, TextView, View } from "../../schema/wire.ts";
import { EditorStore } from "../features/store.ts";

/** shj の側のテスト（pane-apps/editor/gui/backend/internal/session/golden_test.go）が書き出した、やりとりの見本。 */
const SAMPLES = "pane-apps/editor/gui/backend/testdata";

/** v の中の、文章と木。 */
function leaves(v: View | null | undefined): View[] {
  if (!v) return [];
  return v.kind === "split" ? [...leaves(v.first), ...leaves(v.second)] : [v];
}

describe("やりとりの見本を届いたとおりに当てれば、行に欠けが無い", () => {
  it.each(readdirSync(SAMPLES).filter((f) => f.endsWith(".jsonl")))(
    "%s",
    (file) => {
      const store = new EditorStore();
      let side: View | null = null;
      let main: View | null = null;
      for (const line of readFileSync(`${SAMPLES}/${file}`, "utf8").split(
        "\n",
      )) {
        if (!line) continue;
        const { from, message } = JSON.parse(line);
        if (from !== "shj") continue;
        const ch = store.apply([message]);
        expect(ch.lost, line.slice(0, 200)).toBe(false);
        if (ch.shapes.side !== undefined) side = ch.shapes.side;
        if (ch.shapes.main !== undefined) main = ch.shapes.main;
      }
      expect(store.ready).toBe(true);
      expect(main).not.toBeNull();
      for (const v of [...leaves(side), ...leaves(main)]) {
        if (v.kind === "tree" && v.key !== undefined)
          expect(store.nodes(v.key).length, v.key).toBeGreaterThan(0);
        if (v.kind !== "text" || v.key === undefined) continue;
        const text = store.text(v.key)!;
        expect(text.id).toBe((v as TextView).id);
        expect(text.rows.length).toBeGreaterThan(0);
        expect(text.from + text.rows.length).toBeLessThanOrEqual(text.total);
      }
    },
  );
});

/** 決まった並びの乱数。 */
function random(seed: number) {
  let x = seed;
  return (n: number) => {
    x = (x * 1103515245 + 12345) & 0x7fffffff;
    return x % n;
  };
}

/** 行 rows を from から持たせるために送る部分。前に was.from から持たせた行は使い回し、番号のずれだけを送る。 */
function partsOf(
  was: { from: number; rows: Line[] },
  from: number,
  rows: Line[],
): LinePart[] {
  const parts: LinePart[] = [];
  rows.forEach((l, i) => {
    const old = was.rows.indexOf(l);
    const no = from + i;
    const last = parts.at(-1);
    if (old < 0) {
      const fresh = { ...l, no };
      if (last?.lines) last.lines = [...last.lines, fresh];
      else parts.push({ lines: [fresh] });
      return;
    }
    const row = was.from + old;
    const shift = no - row;
    if (last?.n && last.row! + last.n === row && (last.shift ?? 0) === shift)
      last.n++;
    else parts.push({ row, n: 1, ...(shift ? { shift } : {}) });
  });
  return parts;
}

it("行を足す・消す・替える・範囲を動かすのを続けても、文章のとおりの行を持つ", () => {
  const rand = random(7);
  const store = new EditorStore();
  store.apply([{ t: "hello", v: 1 }]);
  let next = 0;
  const line = (): Line => ({ no: 0, w: 4, t: [{ s: `l${next++}` }] });
  let doc = Array.from({ length: 300 }, line);
  let held = { from: 0, rows: [] as Line[] };

  for (let step = 0; step < 400; step++) {
    // 文章を変える
    const at = rand(doc.length + 1);
    const drop = rand(4);
    const add = Array.from({ length: rand(4) }, line);
    doc = [...doc.slice(0, at), ...add, ...doc.slice(at + drop)];
    // 持たせる範囲を変える
    const from = rand(Math.max(1, doc.length - 50));
    const rows = doc.slice(from, from + 40 + rand(100));
    const parts = partsOf(held, from, rows);
    const total = doc.length;
    const ch = store.apply([
      { t: "lines", key: "k", id: "f", total, wide: 4, from, parts },
    ]);
    expect(ch.lost).toBe(false);
    held = { from, rows };
    const got = store.text("k")!;
    expect(got.from).toBe(from);
    expect(
      got.rows.map((r) => [r.no, r.line.t![0]!.s]),
      `${step} 回目`,
    ).toStrictEqual(rows.map((l, i) => [from + i, l.t![0]!.s]));
  }
});
