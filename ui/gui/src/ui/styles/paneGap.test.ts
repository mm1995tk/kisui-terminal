import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { it } from "node:test";

import { DEFAULT_PANE_GAP } from "#base/panes/gap.ts";
import { parseTokens } from "./tokens.ts";

const read = (rel: string) =>
  readFileSync(new URL(rel, import.meta.url), "utf8");

it("すき間の元の値は、CSS と画面の計算で同じ", () => {
  const css = parseTokens(read("./tokens.css"));
  const value = (name: string) => css.find((t) => t.name === name)?.value;
  assert.equal(value("--pane-gap"), "var(--space-8)");
  assert.equal(value("--space-8"), `${DEFAULT_PANE_GAP}px`);
});
