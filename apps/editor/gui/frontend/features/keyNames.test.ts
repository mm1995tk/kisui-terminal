import { expect, it } from "vitest";

import { keyWays } from "./keyNames.ts";

const keys = (text: string) => keyWays(text).map((w) => w.keys);

it("キーの案内を、押し方ごとに、続けて押すキーに分ける", () => {
  expect(keys("Ctrl+S / Space b s")).toStrictEqual([
    ["Ctrl+S"],
    ["Space", "b", "s"],
  ]);
  expect(keys("j/k")).toStrictEqual([["j"], ["k"]]);
  expect(keys("^D/^U")).toStrictEqual([["Ctrl+D"], ["Ctrl+U"]]);
  expect(keys("tab")).toStrictEqual([["Tab"]]);
  expect(keys("")).toStrictEqual([]);
});

it("/ のキーは、区切りと取り違えない", () => {
  expect(keys("/")).toStrictEqual([["/"]]);
  expect(keys("Space /")).toStrictEqual([["Space", "/"]]);
  expect(keys("Ctrl+/")).toStrictEqual([["Ctrl+/"]]);
});

it("効く所は、キーと分ける", () => {
  expect(keyWays("Space b y / y (file tree)")).toStrictEqual([
    { keys: ["Space", "b", "y"], where: "" },
    { keys: ["y"], where: "file tree" },
  ]);
});
