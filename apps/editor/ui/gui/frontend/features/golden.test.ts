// shj の側のテスト（apps/editor/ui/gui/backend/golden_test.go）が書き出した、やりとりの見本を読む。
import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { describe, it } from "node:test";

import { EditorStore } from "./store.ts";
import type { TextView, View } from "../../schema/wire.ts";

const dir = new URL("../../backend/testdata/", import.meta.url);

/** v の中の、文章と木。 */
function leaves(v: View | null | undefined): View[] {
  if (!v) return [];
  return v.kind === "split" ? [...leaves(v.first), ...leaves(v.second)] : [v];
}

describe("shj とのやりとりの見本", () => {
  const files = readdirSync(dir).filter((f) => f.endsWith(".jsonl"));
  it("見本がある", () => assert.ok(files.length > 0));
  for (const file of files)
    it(`${file}：届いたとおりに当てれば、行に欠けが無い`, () => {
      const store = new EditorStore();
      let side: View | null = null;
      let main: View | null = null;
      for (const line of readFileSync(new URL(file, dir), "utf8").split("\n")) {
        if (!line) continue;
        const { from, message } = JSON.parse(line);
        if (from !== "shj") continue;
        const ch = store.apply([message]);
        assert.equal(ch.lost, false, line.slice(0, 200));
        if (ch.shapes.side !== undefined) side = ch.shapes.side;
        if (ch.shapes.main !== undefined) main = ch.shapes.main;
      }
      assert.ok(store.ready);
      assert.ok(main);
      for (const v of [...leaves(side), ...leaves(main)]) {
        if (v.kind === "tree" && v.key !== undefined)
          assert.ok(store.nodes(v.key).length > 0, v.key);
        if (v.kind !== "text" || v.key === undefined) continue;
        const text = store.text(v.key);
        assert.equal(text?.id, (v as TextView).id);
        assert.ok(text!.rows.length > 0);
        assert.ok(text!.from + text!.rows.length <= text!.total);
      }
    });
});
