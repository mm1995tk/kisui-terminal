import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { it } from "node:test";

import { guideRuns } from "./chunk.ts";

it("続いた行の同じ桁の線は、1 本にまとめる", () => {
  assert.deepEqual(
    guideRuns([
      { t: [], g: [0] },
      { t: [], g: [0, 4] },
      { t: [] },
      { t: [], g: [0] },
    ]),
    [
      { col: 0, from: 0, to: 2 },
      { col: 4, from: 1, to: 2 },
      { col: 0, from: 3, to: 4 },
    ],
  );
});

it("行の高さは、CSS と TextView で同じ", () => {
  const read = (f: string) => readFileSync(new URL(f, import.meta.url), "utf8");
  const px = /const ROW_PX = (\d+);/.exec(read("./TextView.tsx"))![1];
  const css = read("./text.css");
  assert.ok(css.includes(`line-height: ${px}px;`));
  assert.match(css, new RegExp(`\\.text-row \\{\\s*height: ${px}px;`));
});
