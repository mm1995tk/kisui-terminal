// shj の側のテスト（apps/editor/gui/backend/internal/session/golden_test.go）が書き出した、やりとりの見本を読む。
import { describe, expect, it } from "vitest";
import { readdirSync, readFileSync } from "node:fs";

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
  it("見本がある", () => expect(files.length > 0).toBeTruthy());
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
        expect(ch.lost, line.slice(0, 200)).toBe(false);
        if (ch.shapes.side !== undefined) side = ch.shapes.side;
        if (ch.shapes.main !== undefined) main = ch.shapes.main;
      }
      expect(store.ready).toBeTruthy();
      expect(main).toBeTruthy();
      for (const v of [...leaves(side), ...leaves(main)]) {
        if (v.kind === "tree" && v.key !== undefined)
          expect(store.nodes(v.key).length > 0, v.key).toBeTruthy();
        if (v.kind !== "text" || v.key === undefined) continue;
        const text = store.text(v.key);
        expect(text?.id).toBe((v as TextView).id);
        expect(text!.rows.length > 0).toBeTruthy();
        expect(text!.from + text!.rows.length <= text!.total).toBeTruthy();
      }
    });
});
