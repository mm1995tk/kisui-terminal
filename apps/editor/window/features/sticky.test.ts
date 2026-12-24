import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { stickyRows } from "./sticky.ts";

// a > b > (c, d), e > f, g
const nodes = [0, 1, 2, 2, 0, 1, 0].map((depth) => ({ depth }));
const at = (row: number) => stickyRows(nodes, row * 20, 20);

describe("上に固定する親フォルダ", () => {
  it("動かしていなければ、フォルダはそのままの場所にあるので、重ねても同じに見える", () =>
    assert.deepEqual(at(0), []));
  it("中身が先頭に来たら、外側から順に固定する", () => {
    assert.deepEqual(at(1), [0, 1]);
    assert.deepEqual(at(2), [0, 1]);
  });
  it("固定した行の下に、もうその中身が無ければ、内側から外れる", () => {
    assert.deepEqual(at(3), [0]);
  });
  it("次のフォルダが先頭に来たら、前のフォルダは外れる", () => {
    assert.deepEqual(at(4), []);
    assert.deepEqual(at(5), [4]);
  });
  it("終わりより下では、何も固定しない", () => assert.deepEqual(at(9), []));
});
