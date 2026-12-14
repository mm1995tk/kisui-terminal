// allowedChars.ts（許す字の表の写し）が、もとの表（core/contextrule/allowed.json）と同じこと。
// 違っていたら、scripts/build-contextrule.sh で作り直す。
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

import { ALLOWED, LIMITS, SPACES, UNICODE_VERSION } from "./allowedChars.ts";

const table = JSON.parse(
  readFileSync(
    new URL("../../../../../core/contextrule/allowed.json", import.meta.url),
    "utf8",
  ),
) as {
  unicode: string;
  allowed: string[];
  spaces: string[];
  limits: Record<string, number>;
};

/** "LO-HI"（16 進）の並びを、始まりと終わりを交互に並べたものにする */
const flat = (ranges: string[]): number[] =>
  ranges.flatMap((r) => r.split("-").map((x) => parseInt(x, 16)));

describe("許す字の表の写し", () => {
  it("もとの表と同じ（Unicode の版・許す字・空白の字・長さの上限）", () => {
    assert.equal(UNICODE_VERSION, table.unicode);
    assert.deepEqual([...ALLOWED], flat(table.allowed));
    assert.deepEqual([...SPACES], flat(table.spaces));
    assert.deepEqual({ ...LIMITS }, table.limits);
  });

  it("範囲は小さい順に並び、重ならない（二分探索で引くので）", () => {
    assert.ok(ALLOWED.length > 0 && ALLOWED.length % 2 === 0);
    for (let i = 0; i < ALLOWED.length; i += 2) {
      assert.ok(ALLOWED[i]! <= ALLOWED[i + 1]!);
      if (i > 0) assert.ok(ALLOWED[i - 1]! < ALLOWED[i]!);
    }
  });
});
