import assert from "node:assert/strict";
import { it } from "node:test";

import { keyWays } from "./keyNames.ts";

const keys = (text: string) => keyWays(text).map((w) => w.keys);

it("キーの案内を、押し方ごとに、続けて押すキーに分ける", () => {
  assert.deepEqual(keys("Ctrl+S / Space b s"), [
    ["Ctrl+S"],
    ["Space", "b", "s"],
  ]);
  assert.deepEqual(keys("j/k"), [["j"], ["k"]]);
  assert.deepEqual(keys("^D/^U"), [["Ctrl+D"], ["Ctrl+U"]]);
  assert.deepEqual(keys("tab"), [["Tab"]]);
  assert.deepEqual(keys(""), []);
});

it("/ のキーは、区切りと取り違えない", () => {
  assert.deepEqual(keys("/"), [["/"]]);
  assert.deepEqual(keys("Space /"), [["Space", "/"]]);
  assert.deepEqual(keys("Ctrl+/"), [["Ctrl+/"]]);
});

it("効く所は、キーと分ける", () => {
  assert.deepEqual(keyWays("Space b y / y (file tree)"), [
    { keys: ["Space", "b", "y"], where: "" },
    { keys: ["y"], where: "file tree" },
  ]);
});
