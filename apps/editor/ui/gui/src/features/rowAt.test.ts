import assert from "node:assert/strict";
import { test } from "node:test";

import { rowAt } from "./rowAt.ts";

const view = { top: 120, bottom: 220 };

test("押した高さの項目。項目の下の余白は -1", () => {
  assert.equal(rowAt(120, view, 120, 20, 3), 0);
  assert.equal(rowAt(179, view, 120, 20, 3), 2);
  assert.equal(rowAt(180, view, 120, 20, 3), -1);
});

test("下へスクロールしていても、見出しの上は、その裏に隠れた項目にならない", () => {
  assert.equal(rowAt(110, view, 20, 20, 50), -1);
  assert.equal(rowAt(120, view, 20, 20, 50), 5);
  assert.equal(rowAt(220, view, 20, 20, 50), -1);
});
