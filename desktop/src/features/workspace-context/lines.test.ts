import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { ContextItem } from "./items.ts";
import { contextLines } from "./lines.ts";

const url = (n: number): ContextItem => ({
  kind: "url",
  url: `https://example.com/${n}`,
  title: "",
});

describe("contextLines（Workspace context と Global context の選べる行）", () => {
  it("どちらかが空でも、区画の最初の番号の行は、その区画の最初の行", () => {
    for (const workspace of [[], [url(1)], [url(1), url(2)]]) {
      for (const global of [[], [url(3)], [url(3), url(4)]]) {
        const { all, from } = contextLines(workspace, global);
        assert.deepEqual(all[from.workspace], {
          scope: "workspace",
          ...(workspace[0] && { item: workspace[0] }),
        });
        assert.deepEqual(all[from.global], {
          scope: "global",
          ...(global[0] && { item: global[0] }),
        });
        assert.equal(from.global, Math.max(1, workspace.length));
        assert.equal(all.length, from.global + Math.max(1, global.length));
      }
    }
  });
});
