// 絵の表（vscodeIcons.gen.ts）が、対応表（features/file-tree/icons.ts）の返しうる絵をすべて持っているか。
// 対応表を変えて scripts/update-vscode-icons.sh を動かし忘れると落ちる。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { allIconNames } from "../../../../features/file-tree/icons.ts";
import { VSCODE_ICONS } from "./vscodeIcons.gen.ts";

describe("VSCODE_ICONS", () => {
  it("対応表の返しうる絵をすべて持つ", () => {
    const missing = allIconNames().filter((n) => !(n in VSCODE_ICONS));
    assert.deepEqual(missing, []);
  });
  it("対応表で使わない絵を持たない", () => {
    const used = new Set(allIconNames());
    assert.deepEqual(
      Object.keys(VSCODE_ICONS).filter((n) => !used.has(n)),
      [],
    );
  });
  it("絵ごとに id がぶつからない", () => {
    const seen = new Map<string, string>();
    for (const [name, icon] of Object.entries(VSCODE_ICONS)) {
      for (const m of icon.body.matchAll(/\sid="([^"]+)"/g)) {
        const owner = seen.get(m[1]);
        assert.ok(
          owner === undefined || owner === name,
          `${m[1]}: ${owner} と ${name}`,
        );
        seen.set(m[1], name);
      }
    }
  });
});
