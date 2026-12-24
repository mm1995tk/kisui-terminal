import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  askedShares,
  loadShares,
  moveShares,
  saveShares,
  type Shares,
} from "./borders.ts";

function memory(saved?: string) {
  const m = new Map<string, string>();
  const store = {
    getItem: () => saved ?? m.get("editor.borders") ?? null,
    setItem: (k: string, v: string) => void m.set(k, v),
  };
  return store;
}

describe("境目の位置", () => {
  it("記録したものを読み戻す", () => {
    const store = memory();
    assert.deepEqual(loadShares(store), {});
    saveShares(store, { side: 0.3, diff: 0.6 });
    assert.deepEqual(loadShares(store), { side: 0.3, diff: 0.6 });
  });

  it("読めない記録と、無い境目・使えない割合は、動かしていないものとする", () => {
    assert.deepEqual(loadShares(undefined), {});
    assert.deepEqual(loadShares(memory("{")), {});
    assert.deepEqual(loadShares(memory("null")), {});
    assert.deepEqual(
      loadShares(
        memory('{"side":0.3,"tree":0,"panes":1,"preview":"0.5","other":0.5}'),
      ),
      { side: 0.3 },
    );
  });

  it("動かしたものだけを変え、割合が 0 のものは、動かす前の所に戻す", () => {
    const was: Shares = { side: 0.3, diff: 0.6 };
    assert.deepEqual(moveShares(was, { diff: 0, tree: 0.4 }), {
      side: 0.3,
      tree: 0.4,
    });
    assert.deepEqual(was, { side: 0.3, diff: 0.6 });
  });

  it("shj が送り返しただけの位置は、動かしたことにしない", () => {
    assert.deepEqual(
      askedShares(
        { side: 0.20001, tree: 0.75, panes: 0 },
        { side: 0.2, tree: 0.7, panes: 0.5 },
      ),
      { tree: 0.75, panes: 0 },
    );
  });
});
