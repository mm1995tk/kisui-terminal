import { expect, test } from "vitest";

import { rowAt } from "./rowAt.ts";

const view = { top: 120, bottom: 220 };

test("押した高さの項目。項目の下の余白は -1", () => {
  expect(rowAt(120, view, 120, 20, 3)).toBe(0);
  expect(rowAt(179, view, 120, 20, 3)).toBe(2);
  expect(rowAt(180, view, 120, 20, 3)).toBe(-1);
});

test("下へスクロールしていても、見出しの上は、その裏に隠れた項目にならない", () => {
  expect(rowAt(110, view, 20, 20, 50)).toBe(-1);
  expect(rowAt(120, view, 20, 20, 50)).toBe(5);
  expect(rowAt(220, view, 20, 20, 50)).toBe(-1);
});
