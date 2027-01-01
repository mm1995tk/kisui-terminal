import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { confirmKey } from "#ui-kit/components/confirm/confirmKey.ts";
import { confirmFooter } from "./confirmFooter.ts";

describe("確かめている間の Key footer", () => {
  it("y と n だけを出し、どちらも問いの判定が受ける", () => {
    const rows = confirmFooter("close");
    assert.deepEqual(
      rows.map((r) => r.items.map((i) => i.keys.join(" "))),
      [["y", "n"]],
    );
    for (const i of rows[0]!.items)
      for (const p of i.probes)
        assert.notEqual(
          confirmKey({
            key: p,
            ctrlKey: false,
            altKey: false,
            metaKey: false,
          }),
          null,
          p,
        );
  });
});
