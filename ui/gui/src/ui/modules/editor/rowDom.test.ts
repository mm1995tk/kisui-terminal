import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { it } from "node:test";

import type { Line } from "../../../features/editor/wire.ts";
import { guideRuns } from "./rowDom.ts";

const row = (more: Partial<Line>) => ({
  no: 0,
  line: { no: 0, w: 0, ...more },
});

it("続いた行の同じ桁・同じ色の線は、1 本にまとめる", () => {
  const rows = [
    row({ g: [0] }),
    row({ g: [0, 4], gb: [4] }),
    row({ g: [0, 4] }),
    undefined,
    row({ g: [0] }),
  ];
  assert.deepEqual(
    guideRuns(rows, (_, bright) => (bright ? "b" : "n")),
    [
      { col: 0, color: "n", from: 0, to: 3 },
      { col: 4, color: "b", from: 1, to: 2 },
      { col: 4, color: "n", from: 2, to: 3 },
      { col: 0, color: "n", from: 4, to: 5 },
    ],
  );
});

it("行の高さは、CSS と計算で同じ", () => {
  const read = (f: string) => readFileSync(new URL(f, import.meta.url), "utf8");
  const px = (f: string, name: string) =>
    new RegExp(`const ${name} = (\\d+);`).exec(read(f))![1];
  const css = read("./editor.css");
  const height = (cls: string) =>
    new RegExp(`\\n\\.${cls} \\{[^}]*?\\n  height: (\\d+)px;`).exec(css)![1];
  assert.equal(height("ed-node"), px("./TreePane.tsx", "NODE_PX"));
  assert.equal(height("ed-item"), px("./ListBody.tsx", "ITEM_PX"));
});
