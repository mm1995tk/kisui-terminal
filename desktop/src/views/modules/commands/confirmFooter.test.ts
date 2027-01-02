import { describe, expect, it } from "vitest";

import { confirmKey } from "#ui-kit/components/confirm/confirmKey.ts";
import { confirmFooter } from "./confirmFooter.ts";

describe("確かめている間の Key footer", () => {
  it("y と n だけを出し、どちらも問いの判定が受ける", () => {
    const rows = confirmFooter("close");
    expect(rows.map((r) => r.items.map((i) => i.keys.join(" ")))).toStrictEqual(
      [["y", "n"]],
    );
    for (const i of rows[0]!.items)
      for (const p of i.probes)
        expect(
          confirmKey({
            key: p,
            ctrlKey: false,
            altKey: false,
            metaKey: false,
          }),
          p,
        ).not.toBeNull();
  });
});
